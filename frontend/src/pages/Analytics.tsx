import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer, CartesianGrid, Legend } from 'recharts';
import { api } from '../api/client';
import { TrendChart } from '../components/TrendChart';

export const Analytics: React.FC = () => {
  const trends = useQuery({ queryKey: ['trends'], queryFn: api.getTrends });
  const compare = useQuery({ queryKey: ['productsCompare'], queryFn: api.getProductsCompare });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Resource & Product Analytics</h1>
        <p className="text-sm text-slate-500">Daily energy & water trends alongside per-unit intensity comparison by product.</p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <TrendChart data={trends.data || []} metric="energy_kwh" title="Daily Energy Consumption (kWh)" />
        <TrendChart data={trends.data || []} metric="water_l" title="Daily Water Consumption (L)" />
      </div>

      <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <h3 className="mb-4 text-base font-semibold text-slate-900">Per-Unit Intensity Comparison by Product</h3>
        <div className="h-72 w-full">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={compare.data || []}>
              <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
              <XAxis dataKey="product_code" tick={{ fontSize: 12 }} />
              <YAxis tick={{ fontSize: 12 }} />
              <Tooltip />
              <Legend />
              <Bar dataKey="energy_per_unit" name="kWh / unit" fill="#0ea5e9" radius={[4, 4, 0, 0]} />
              <Bar dataKey="co2e_per_unit" name="kgCO₂e / unit" fill="#10b981" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>
    </div>
  );
};
