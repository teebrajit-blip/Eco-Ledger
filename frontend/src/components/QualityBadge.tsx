import React from 'react';

interface QualityBadgeProps {
  level: 'measured' | 'allocated' | 'estimated' | string;
}

const styles: Record<string, string> = {
  measured: 'bg-emerald-100 text-emerald-800 border-emerald-200',
  allocated: 'bg-amber-100 text-amber-800 border-amber-200',
  estimated: 'bg-rose-100 text-rose-800 border-rose-200',
};

export const QualityBadge: React.FC<QualityBadgeProps> = ({ level }) => {
  const key = level.toLowerCase();
  const cls = styles[key] || 'bg-slate-100 text-slate-700 border-slate-200';
  return (
    <span className={`inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium capitalize ${cls}`}>
      {key}
    </span>
  );
};
