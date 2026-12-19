import React from 'react';
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer, Legend } from 'recharts';
import { CheckCircle2, AlertTriangle } from 'lucide-react';
import { WaterfallResponse } from '../api/client';

interface WaterfallProps {
  data?: WaterfallResponse;
  onResourceChange?: (res: string) => void;
  resource?: string;
}

export const Waterfall: React.FC<WaterfallProps> = ({ data, onResourceChange, resource = 'electricity' }) => {
  if (!data || !data.has_run) {
    return (
      <div className="rounded-xl border border-slate-200 bg-white p-5 text-sm text-slate-500">
        Run a calculation to inspect the energy conservation waterfall.
      </div>
    );
  }

  const unit = resource === 'electricity' ? 'kWh' : resource === 'water' ? 'L' : 'm³';
  const chartData = [
    { name: 'Metered Total', metered: Number(data.metered_total.toFixed(2)), batches: 0, idle: 0, overhead: 0 },
    {
      name: 'Allocated Split',
      metered: 0,
      batches: Number(data.batches_total.toFixed(2)),
      idle: Number(data.idle_total.toFixed(2)),
      overhead: Number(data.overhead_total.toFixed(2)),
    },
  ];

  return (
    <div className="print-card rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 className="text-base font-semibold text-slate-900">Conservation Waterfall ({unit})</h3>
          <p className="text-xs text-slate-500">Metered total vs. Batches + Idle + Overhead</p>
        </div>
        <div className="flex items-center gap-2">
          {onResourceChange && (
            <select
              value={resource}
              onChange={(e) => onResourceChange(e.target.value)}
              className="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-700"
            >
              <option value="electricity">Electricity (kWh)</option>
              <option value="water">Water (L)</option>
              <option value="gas">Gas (m³)</option>
            </select>
          )}
          {data.conservation_passed ? (
            <span className="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700">
              <CheckCircle2 className="h-3.5 w-3.5" /> Conserved (Δ={data.conservation_max_diff.toExponential(1)})
            </span>
          ) : (
            <span className="inline-flex items-center gap-1 rounded-full border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-semibold text-rose-700">
              <AlertTriangle className="h-3.5 w-3.5" /> Conservation Failed
            </span>
          )}
        </div>
      </div>

      <div className="h-64 w-full">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={chartData} margin={{ top: 10, right: 20, left: 0, bottom: 5 }}>
            <XAxis dataKey="name" tick={{ fontSize: 12 }} />
            <YAxis tick={{ fontSize: 12 }} />
            <Tooltip />
            <Legend />
            <Bar dataKey="metered" name={`Metered (${unit})`} stackId="a" fill="#0f172a" radius={[4, 4, 0, 0]} />
            <Bar dataKey="batches" name="Batches" stackId="b" fill="#10b981" />
            <Bar dataKey="idle" name="Idle" stackId="b" fill="#f59e0b" />
            <Bar dataKey="overhead" name="Overhead" stackId="b" fill="#64748b" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};
