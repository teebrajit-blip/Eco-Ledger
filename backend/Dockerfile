FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /ecoledger-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /ecoledger-seed ./cmd/seed

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /ecoledger-api /usr/local/bin/ecoledger-api
COPY --from=builder /ecoledger-seed /usr/local/bin/ecoledger-seed
EXPOSE 8080
CMD ["ecoledger-api"]
