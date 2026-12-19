import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { ScatterChart, Scatter, XAxis, YAxis, Tooltip, ResponsiveContainer, CartesianGrid, BarChart, Bar } from 'recharts';
import { api } from '../api/client';
import { Sparkles, AlertTriangle } from 'lucide-react';

export const Insights: React.FC = () => {
  const { data } = useQuery({ queryKey: ['anomalies'], queryFn: api.getAnomalies });
  const scatter = data?.scatter || [];
  const normalPts = scatter.filter((p) => !p.is_anomaly);
  const anomPts = scatter.filter((p) => p.is_anomaly);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">AI Insights & Anomaly Detection</h1>
        <p className="text-sm text-slate-500">
          Two-pass OLS baseline regression (<code className="rounded bg-slate-100 px-1">expected = a·qty + b·hours + c</code>) with z-score & IQR cross-check.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
          <h3 className="mb-1 text-base font-semibold text-slate-900">Expected vs Actual Energy (kWh)</h3>
          <p className="mb-4 text-xs text-slate-500">Red points are flagged anomalies (|z| ≥ 2.5 & beyond 1.5×IQR)</p>
          <div className="h-64 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <ScatterChart margin={{ top: 10, right: 16, bottom: 5, left: 0 }}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                <XAxis type="number" dataKey="expected_energy" name="Expected (kWh)" tick={{ fontSize: 11 }} />
                <YAxis type="number" dataKey="actual_energy" name="Actual (kWh)" tick={{ fontSize: 11 }} />
                <Tooltip cursor={{ strokeDasharray: '3 3' }} />
                <Scatter name="Normal Batches" data={normalPts} fill="#10b981" />
                <Scatter name="Flagged Anomalies" data={anomPts} fill="#e11d48" />
              </ScatterChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
          <h3 className="mb-1 text-base font-semibold text-slate-900">Machine-Wise Idle Share (%)</h3>
          <p className="mb-4 text-xs text-slate-500">Proportion of metered electricity consumed while no batch was active</p>
          <div className="h-64 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={(data?.idle_by_machine || []).map((m) => ({
                  ...m,
                  idle_pct: Number((m.idle_share * 100).toFixed(1)),
                }))}
              >
                <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                <XAxis dataKey="machine" tick={{ fontSize: 12 }} />
                <YAxis unit="%" tick={{ fontSize: 11 }} />
                <Tooltip />
                <Bar dataKey="idle_pct" name="Idle Share (%)" fill="#f59e0b" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <div className="mb-3 flex items-center gap-2">
          <Sparkles className="h-4 w-4 text-emerald-600" />
          <h3 className="text-base font-semibold text-slate-900">Flagged Batches with Plain-Language Explanations</h3>
        </div>
        <div className="divide-y divide-slate-100">
          {(data?.anomalies || []).map((a) => (
            <div key={a.id} className="py-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <AlertTriangle className={`h-4 w-4 ${a.severity === 'high' ? 'text-rose-600' : 'text-amber-600'}`} />
                  <span className="font-mono font-bold text-slate-900">{a.batch_code}</span>
                  <span className="text-xs text-slate-500">{a.product_code} · {a.metric}</span>
                </div>
                <div className="text-xs text-slate-600">
                  Expected <span className="font-semibold">{a.expected.toFixed(1)}</span> vs Actual{' '}
                  <span className="font-semibold text-rose-700">{a.actual.toFixed(1)}</span> (z={a.z_score.toFixed(2)})
                </div>
              </div>
              <p className="mt-1 text-sm text-slate-700">{a.explanation?.summary}</p>
            </div>
          ))}
          {(!data?.anomalies || data.anomalies.length === 0) && (
            <p className="py-4 text-sm text-slate-500">No anomalies detected yet.</p>
          )}
        </div>
      </div>
    </div>
  );
};
