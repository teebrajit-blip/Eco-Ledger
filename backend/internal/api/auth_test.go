package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ecoledger/backend/internal/auth"
	"ecoledger/backend/internal/store"

	"github.com/gin-gonic/gin"
)

type fakeAuthStore struct {
	usersByEmail map[string]*store.User
	usersByID    map[int]*store.User
	sessions     map[string]fakeSession
	nextID       int
}

type fakeSession struct {
	userID    int
	expiresAt time.Time
}

func newFakeAuthStore() *fakeAuthStore {
	return &fakeAuthStore{
		usersByEmail: map[string]*store.User{},
		usersByID:    map[int]*store.User{},
		sessions:     map[string]fakeSession{},
		nextID:       1,
	}
}

func (f *fakeAuthStore) GetUserByEmail(_ context.Context, email string) (*store.User, error) {
	u, ok := f.usersByEmail[email]
	if !ok {
		return nil, store.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeAuthStore) CreateUser(_ context.Context, email, passwordHash string) (*store.User, error) {
	if _, exists := f.usersByEmail[email]; exists {
		return nil, store.ErrEmailExists
	}
	u := &store.User{ID: f.nextID, Email: email, PasswordHash: passwordHash}
	f.nextID++
	f.usersByEmail[email] = u
	f.usersByID[u.ID] = u
	return u, nil
}

func (f *fakeAuthStore) CreateSession(_ context.Context, userID int, tokenHash string, expiresAt time.Time) error {
	f.sessions[tokenHash] = fakeSession{userID: userID, expiresAt: expiresAt}
	return nil
}

func (f *fakeAuthStore) GetSessionUser(_ context.Context, tokenHash string) (*store.User, time.Time, error) {
	sess, ok := f.sessions[tokenHash]
	if !ok || !sess.expiresAt.After(time.Now().UTC()) {
		return nil, time.Time{}, store.ErrSessionNotFound
	}
	u, ok := f.usersByID[sess.userID]
	if !ok {
		return nil, time.Time{}, store.ErrSessionNotFound
	}
	return u, sess.expiresAt, nil
}

func (f *fakeAuthStore) DeleteSession(_ context.Context, tokenHash string) error {
	delete(f.sessions, tokenHash)
	return nil
}

func (f *fakeAuthStore) DeleteExpiredSessions(_ context.Context) error {
	now := time.Now().UTC()
	for k, v := range f.sessions {
		if !v.expiresAt.After(now) {
			delete(f.sessions, k)
		}
	}
	return nil
}

func setupTestRouter(fake *fakeAuthStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	srv := &Server{Auth: fake}
	srv.RegisterRoutes(r)
	return r
}

func jsonReq(t *testing.T, method, path string, body any, cookie *http.Cookie) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return req
}

func findSessionCookie(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	return nil
}

func TestAuth_FullSessionLifecycle(t *testing.T) {
	fake := newFakeAuthStore()
	r := setupTestRouter(fake)

	// 1. Health endpoint is public
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected /health 200, got %d", w.Code)
	}

	// 2. Protected endpoints reject unauthenticated requests
	for _, path := range []string{"/api/auth/me", "/api/summary", "/api/batches", "/api/quality"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected %s 401 without session, got %d", path, w.Code)
		}
	}

	// 3. Register rejects weak password
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/register", map[string]string{
		"email": "alice@example.com", "password": "short",
	}, nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d", w.Code)
	}

	// 4. Register creates bcrypt-hashed user and HttpOnly session cookie
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/register", map[string]string{
		"email": "Alice@Example.com", "password": "super-secret-password",
	}, nil))
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d body=%s", w.Code, w.Body.String())
	}
	cookie := findSessionCookie(w)
	if cookie == nil || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("expected HttpOnly SameSite=Lax session cookie, got %+v", cookie)
	}
	// Stored password must be bcrypt hash, not plaintext
	u := fake.usersByEmail["alice@example.com"]
	if u == nil || !auth.IsBcryptHash(u.PasswordHash) || u.PasswordHash == "super-secret-password" {
		t.Fatalf("expected bcrypt hash in store, got %+v", u)
	}
	// Stored session must be SHA-256 hash of raw token, not raw token
	if _, rawStored := fake.sessions[cookie.Value]; rawStored {
		t.Fatalf("raw session token must not be stored in DB")
	}
	if _, hashStored := fake.sessions[auth.HashToken(cookie.Value)]; !hashStored {
		t.Fatalf("expected SHA-256 token hash in DB")
	}

	// 5. Duplicate register returns 409
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/register", map[string]string{
		"email": "alice@example.com", "password": "another-password-123",
	}, nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate email, got %d", w.Code)
	}

	// 6. /api/auth/me works with valid cookie
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodGet, "/api/auth/me", nil, cookie))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/me, got %d", w.Code)
	}

	// 7. Forged cookie is rejected
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodGet, "/api/auth/me", nil, &http.Cookie{
		Name: auth.SessionCookieName, Value: "forged-token",
	}))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on forged cookie, got %d", w.Code)
	}

	// 8. Logout invalidates session server-side
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/logout", nil, cookie))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodGet, "/api/auth/me", nil, cookie))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", w.Code)
	}

	// 9. Login rejects wrong password & unknown email
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/login", map[string]string{
		"email": "alice@example.com", "password": "wrong-password",
	}, nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/login", map[string]string{
		"email": "ghost@example.com", "password": "super-secret-password",
	}, nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unknown email, got %d", w.Code)
	}

	// 10. Login succeeds and creates fresh session; expired session is rejected
	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodPost, "/api/auth/login", map[string]string{
		"email": "alice@example.com", "password": "super-secret-password",
	}, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", w.Code)
	}
	loginCookie := findSessionCookie(w)
	if loginCookie == nil || loginCookie.Value == cookie.Value {
		t.Fatalf("expected new distinct session token on login")
	}

	// Expire it
	hashKey := auth.HashToken(loginCookie.Value)
	sess := fake.sessions[hashKey]
	sess.expiresAt = time.Now().UTC().Add(-1 * time.Minute)
	fake.sessions[hashKey] = sess

	w = httptest.NewRecorder()
	r.ServeHTTP(w, jsonReq(t, http.MethodGet, "/api/auth/me", nil, loginCookie))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on expired session, got %d", w.Code)
	}
}
