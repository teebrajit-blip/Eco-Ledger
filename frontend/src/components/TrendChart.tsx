import React from 'react';
import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer, CartesianGrid } from 'recharts';
import { TrendPoint } from '../api/client';

interface TrendChartProps {
  data: TrendPoint[];
  metric?: 'co2e_kg' | 'energy_kwh' | 'water_l';
  title?: string;
}

const labels: Record<string, { label: string; color: string }> = {
  co2e_kg: { label: 'Carbon (kgCO₂e)', color: '#10b981' },
  energy_kwh: { label: 'Energy (kWh)', color: '#0ea5e9' },
  water_l: { label: 'Water (L)', color: '#6366f1' },
};

export const TrendChart: React.FC<TrendChartProps> = ({ data, metric = 'co2e_kg', title }) => {
  const cfg = labels[metric];
  return (
    <div className="print-card rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="mb-4">
        <h3 className="text-base font-semibold text-slate-900">{title || `Daily ${cfg.label}`}</h3>
        <p className="text-xs text-slate-500">Aggregated across all production batches per day</p>
      </div>
      <div className="h-64 w-full">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ top: 10, right: 16, left: 0, bottom: 5 }}>
            <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
            <XAxis dataKey="day" tick={{ fontSize: 11 }} />
            <YAxis tick={{ fontSize: 11 }} />
            <Tooltip />
            <Area
              type="monotone"
              dataKey={metric}
              name={cfg.label}
              stroke={cfg.color}
              fill={cfg.color}
              fillOpacity={0.18}
              strokeWidth={2}
            />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};
