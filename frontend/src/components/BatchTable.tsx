import React from 'react';
import { BatchRow } from '../api/client';
import { QualityBadge } from './QualityBadge';
import { AlertCircle } from 'lucide-react';

interface BatchTableProps {
  batches: BatchRow[];
  onSelect: (batch: BatchRow) => void;
  selectedId?: number | null;
}

export const BatchTable: React.FC<BatchTableProps> = ({ batches, onSelect, selectedId }) => {
  return (
    <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white shadow-sm">
      <table className="min-w-full divide-y divide-slate-200 text-sm">
        <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-500">
          <tr>
            <th className="px-4 py-3">Batch</th>
            <th className="px-4 py-3">Product</th>
            <th className="px-4 py-3 text-right">Qty</th>
            <th className="px-4 py-3 text-right">kWh / unit</th>
            <th className="px-4 py-3 text-right">L / unit</th>
            <th className="px-4 py-3 text-right">CO₂e (kg)</th>
            <th className="px-4 py-3">Quality</th>
            <th className="px-4 py-3">Status</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {batches.map((b) => {
            const level = b.measured_share >= 0.7 ? 'measured' : b.measured_share > 0 ? 'allocated' : 'estimated';
            const isSelected = selectedId === b.id;
            return (
              <tr
                key={b.id}
                onClick={() => onSelect(b)}
                className={`cursor-pointer transition-colors hover:bg-emerald-50/50 ${isSelected ? 'bg-emerald-50' : ''}`}
              >
                <td className="px-4 py-3 font-mono font-semibold text-slate-900">{b.batch_code}</td>
                <td className="px-4 py-3 text-slate-700">{b.product_code}</td>
                <td className="px-4 py-3 text-right tabular-nums">{b.quantity.toFixed(0)}</td>
                <td className="px-4 py-3 text-right tabular-nums">{b.energy_per_unit.toFixed(3)}</td>
                <td className="px-4 py-3 text-right tabular-nums">{b.water_per_unit.toFixed(2)}</td>
                <td className="px-4 py-3 text-right font-semibold tabular-nums text-slate-900">{b.co2e_kg.toFixed(2)}</td>
                <td className="px-4 py-3">
                  <div className="flex items-center gap-1.5">
                    <QualityBadge level={level} />
                    <span className="text-xs text-slate-500">{(b.measured_share * 100).toFixed(0)}%</span>
                  </div>
                </td>
                <td className="px-4 py-3">
                  {b.anomaly_severity ? (
                    <span
                      className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-semibold ${
                        b.anomaly_severity === 'high'
                          ? 'bg-rose-100 text-rose-800'
                          : 'bg-amber-100 text-amber-800'
                      }`}
                    >
                      <AlertCircle className="h-3 w-3" /> {b.anomaly_severity}
                    </span>
                  ) : (
                    <span className="text-xs text-slate-400">Normal</span>
                  )}
                </td>
              </tr>
            );
          })}
          {batches.length === 0 && (
            <tr>
              <td colSpan={8} className="px-4 py-8 text-center text-slate-500">
                No batches match the current filters.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
};
