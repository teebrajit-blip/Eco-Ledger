import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../api/client';
import { BatchTable } from '../components/BatchTable';
import { ExplainDrawer } from '../components/ExplainDrawer';

export const Ledger: React.FC = () => {
  const [product, setProduct] = useState('');
  const [anomalousOnly, setAnomalousOnly] = useState(false);
  const [selectedBatchId, setSelectedBatchId] = useState<number | null>(null);

  const { data: batches = [], isLoading } = useQuery({
    queryKey: ['batches', product, anomalousOnly],
    queryFn: () => api.getBatches({ product: product || undefined, anomalous: anomalousOnly || undefined }),
  });

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Batch Footprint Ledger</h1>
          <p className="text-sm text-slate-500">Click any batch row to open the Explain drawer and inspect its full audit trace.</p>
        </div>

        <div className="flex items-center gap-3">
          <select
            value={product}
            onChange={(e) => setProduct(e.target.value)}
            className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm text-slate-700"
          >
            <option value="">All Products</option>
            <option value="WIDGET-A">WIDGET-A</option>
            <option value="WIDGET-B">WIDGET-B</option>
            <option value="GASKET-C">GASKET-C</option>
            <option value="HOUSING-D">HOUSING-D</option>
          </select>

          <label className="flex cursor-pointer items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-sm text-slate-700">
            <input
              type="checkbox"
              checked={anomalousOnly}
              onChange={(e) => setAnomalousOnly(e.target.checked)}
              className="accent-emerald-600"
            />
            Anomalous only
          </label>
        </div>
      </div>

      {isLoading ? (
        <div className="rounded-xl border border-slate-200 bg-white p-8 text-center text-sm text-slate-500">Loading ledger...</div>
      ) : (
        <BatchTable batches={batches} selectedId={selectedBatchId} onSelect={(b) => setSelectedBatchId(b.id)} />
      )}

      <ExplainDrawer batchId={selectedBatchId} onClose={() => setSelectedBatchId(null)} />
    </div>
  );
};
