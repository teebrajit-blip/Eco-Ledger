import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { X, Download, ShieldCheck } from 'lucide-react';
import { api } from '../api/client';
import { QualityBadge } from './QualityBadge';

interface ExplainDrawerProps {
  batchId: number | null;
  onClose: () => void;
}

export const ExplainDrawer: React.FC<ExplainDrawerProps> = ({ batchId, onClose }) => {
  const { data, isLoading, error } = useQuery({
    queryKey: ['explain', batchId],
    queryFn: () => api.explainBatch(batchId!),
    enabled: batchId !== null,
  });

  if (batchId === null) return null;

  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-slate-900/40 backdrop-blur-[1px]">
      <div className="flex h-full w-full max-w-2xl flex-col bg-white shadow-2xl">
        <div className="flex items-center justify-between border-b border-slate-200 px-6 py-4">
          <div>
            <h2 className="text-lg font-bold text-slate-900">
              Audit Trace {data ? `— ${data.batch.batch_code}` : ''}
            </h2>
            <p className="text-xs text-slate-500">Every number traced from source readings to final CO₂e</p>
          </div>
          <button onClick={onClose} className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100">
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="flex-1 space-y-5 overflow-y-auto p-6 text-sm">
          {isLoading && <div className="text-slate-500">Loading audit trace...</div>}
          {error && <div className="rounded-lg bg-rose-50 p-3 text-rose-700">{(error as Error).message}</div>}

          {data && (
            <>
              {/* Step 1: Batch Window */}
              <section className="rounded-xl border border-slate-200 p-4">
                <div className="mb-2 text-xs font-bold uppercase tracking-wider text-emerald-700">
                  1. Production Batch & Time Window
                </div>
                <div className="grid grid-cols-2 gap-2 text-xs">
                  <div><span className="text-slate-500">Product:</span> <span className="font-semibold">{data.batch.product_code}</span></div>
                  <div><span className="text-slate-500">Quantity:</span> <span className="font-semibold">{data.batch.quantity} units</span></div>
                  <div><span className="text-slate-500">Start:</span> <span className="font-mono">{new Date(data.batch.start_ts).toISOString()}</span></div>
                  <div><span className="text-slate-500">End:</span> <span className="font-mono">{new Date(data.batch.end_ts).toISOString()}</span></div>
                </div>
              </section>

              {/* Step 2: Allocation Slices */}
              <section className="rounded-xl border border-slate-200 p-4">
                <div className="mb-2 text-xs font-bold uppercase tracking-wider text-emerald-700">
                  2. Source Meter Slices & Allocation Method
                </div>
                <div className="mb-3 space-y-1 text-xs text-slate-600">
                  {Object.entries(data.allocation_methods).map(([k, desc]) => (
                    <div key={k} className="flex items-center gap-2">
                      <QualityBadge level={k} />
                      <span>{desc}</span>
                    </div>
                  ))}
                </div>
                {Object.entries(data.slices_by_resource).map(([res, slices]) => (
                  <div key={res} className="mt-3">
                    <div className="mb-1 text-xs font-semibold capitalize text-slate-800">
                      {res} ({slices.length} slices)
                    </div>
                    <div className="max-h-40 overflow-y-auto rounded border border-slate-100">
                      <table className="min-w-full text-xs">
                        <thead className="bg-slate-50 text-slate-500">
                          <tr>
                            <th className="px-2 py-1 text-left">Slice End (UTC)</th>
                            <th className="px-2 py-1 text-left">Meter</th>
                            <th className="px-2 py-1 text-right">Amount</th>
                            <th className="px-2 py-1 text-left">Level</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                          {slices.slice(0, 24).map((sl, i) => (
                            <tr key={i}>
                              <td className="px-2 py-1 font-mono">{new Date(sl.slice_end).toISOString().slice(11, 16)}</td>
                              <td className="px-2 py-1">{sl.machine}</td>
                              <td className="px-2 py-1 text-right tabular-nums">{sl.amount.toFixed(4)}</td>
                              <td className="px-2 py-1"><QualityBadge level={sl.level} /></td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </div>
                ))}
              </section>

              {/* Step 3: Emission Factor & Hourly Multipliers */}
              <section className="rounded-xl border border-slate-200 p-4">
                <div className="mb-2 text-xs font-bold uppercase tracking-wider text-emerald-700">
                  3. Emission Factor & Illustrative Grid Multipliers
                </div>
                {data.emission_factor && (
                  <div className="mb-2 rounded-lg bg-slate-50 p-2.5 text-xs">
                    <div>
                      <span className="font-semibold">{data.emission_factor.value} {data.emission_factor.unit}</span>{' '}
                      (Scope {data.emission_factor.scope}, {data.emission_factor.region})
                    </div>
                    <div className="text-slate-500">
                      Source: {data.emission_factor.source} · Version: {data.emission_factor.version}
                    </div>
                  </div>
                )}
                <div className="flex flex-wrap gap-1.5 text-xs">
                  {Object.entries(data.hourly_multipliers).map(([hr, mult]) => (
                    <span key={hr} className="rounded border border-slate-200 bg-slate-50 px-2 py-0.5 font-mono">
                      {hr.padStart(2, '0')}:00 → ×{mult.toFixed(2)}
                    </span>
                  ))}
                </div>
              </section>

              {/* Step 4: Formula & Result */}
              <section className="rounded-xl border border-emerald-200 bg-emerald-50/40 p-4">
                <div className="mb-2 text-xs font-bold uppercase tracking-wider text-emerald-800">
                  4. Formula & Final Footprint
                </div>
                <p className="rounded bg-white p-2.5 font-mono text-xs text-slate-800">{data.formula}</p>
                <div className="mt-3 grid grid-cols-4 gap-2 text-center text-xs">
                  <div className="rounded bg-white p-2">
                    <div className="text-slate-500">Energy</div>
                    <div className="font-bold text-slate-900">{data.totals.energy_kwh.toFixed(2)} kWh</div>
                  </div>
                  <div className="rounded bg-white p-2">
                    <div className="text-slate-500">Water</div>
                    <div className="font-bold text-slate-900">{data.totals.water_l.toFixed(1)} L</div>
                  </div>
                  <div className="rounded bg-white p-2">
                    <div className="text-slate-500">Gas</div>
                    <div className="font-bold text-slate-900">{data.totals.gas_m3.toFixed(2)} m³</div>
                  </div>
                  <div className="rounded bg-white p-2">
                    <div className="text-slate-500">Carbon</div>
                    <div className="font-bold text-emerald-700">{data.totals.co2e_kg.toFixed(2)} kg</div>
                  </div>
                </div>
              </section>

              {/* Step 5: Run Hash */}
              <section className="flex items-center justify-between rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs">
                <div className="flex items-center gap-2">
                  <ShieldCheck className="h-4 w-4 text-emerald-600" />
                  <span>Run #{data.run_id} Hash:</span>
                  <code className="font-mono text-slate-700">{data.run_hash.slice(0, 18)}...</code>
                </div>
                <button
                  onClick={() =>
                    api.downloadCsv(
                      api.batchReportCsvUrl(data.batch.id),
                      `ecoledger_batch_${data.batch.batch_code}.csv`
                    )
                  }
                  className="inline-flex items-center gap-1 rounded-lg bg-slate-900 px-3 py-1.5 font-medium text-white hover:bg-slate-800"
                >
                  <Download className="h-3.5 w-3.5" /> CSV
                </button>
              </section>
            </>
          )}
        </div>
      </div>
    </div>
  );
};
