import React from 'react';

interface KpiCardProps {
  title: string;
  value: string;
  subtitle?: string;
  accent?: 'emerald' | 'sky' | 'amber' | 'rose' | 'slate';
  icon?: React.ReactNode;
}

const accentMap = {
  emerald: 'border-emerald-200 bg-emerald-50/40 text-emerald-700',
  sky: 'border-sky-200 bg-sky-50/40 text-sky-700',
  amber: 'border-amber-200 bg-amber-50/40 text-amber-700',
  rose: 'border-rose-200 bg-rose-50/40 text-rose-700',
  slate: 'border-slate-200 bg-white text-slate-700',
};

export const KpiCard: React.FC<KpiCardProps> = ({ title, value, subtitle, accent = 'slate', icon }) => {
  return (
    <div className="print-card rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium uppercase tracking-wider text-slate-500">{title}</span>
        {icon && <div className={`rounded-lg p-1.5 ${accentMap[accent]}`}>{icon}</div>}
      </div>
      <div className="mt-2 text-2xl font-bold tracking-tight text-slate-900">{value}</div>
      {subtitle && <div className="mt-1 text-xs text-slate-500">{subtitle}</div>}
    </div>
  );
};
