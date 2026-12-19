'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import RoleGuard from '@/components/RoleGuard';
import { Ticket } from '@/types/ticket';

export default function AdminPage() {
  const router = useRouter();
  const [tickets, setTickets] = useState<Ticket[]>([]);

  const handleLogout = () => {
    localStorage.clear();
    router.push('/login');
  };

  useEffect(() => {
    const token = localStorage.getItem('token');
    if (!token) return;
    fetch('http://localhost:8080/api/v1/tickets', {
      headers: { Authorization: `Bearer ${token}` },
    })
      .then((res) => (res.ok ? res.json() : []))
      .then((data) => setTickets(data));
  }, []);

  return (
    <RoleGuard allowedRoles={['admin']}>
      <main className="min-h-screen bg-slate-50 p-8 text-slate-800">
        <div className="max-w-6xl mx-auto space-y-6">
          <header className="border-b pb-4 flex justify-between items-center">
            <div>
              <h1 className="text-2xl font-bold text-slate-900">Panel Kontrol Administrator</h1>
              <p className="text-sm text-slate-500">Pemantauan Global & Manajemen Sistem Helpdesk</p>
            </div>
            <button onClick={handleLogout} className="bg-slate-200 hover:bg-slate-300 px-4 py-2 rounded-lg text-sm font-medium">
              Keluar
            </button>
          </header>

          {/* Kartu Ringkasan */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="bg-white p-5 rounded-xl border border-slate-200">
              <p className="text-sm text-slate-500">Total Semua Tiket</p>
              <p className="text-3xl font-bold text-slate-900 mt-1">{tickets.length}</p>
            </div>
            <div className="bg-white p-5 rounded-xl border border-slate-200">
              <p className="text-sm text-slate-500">Tiket Open</p>
              <p className="text-3xl font-bold text-amber-600 mt-1">
                {tickets.filter((t) => t.status === 'open').length}
              </p>
            </div>
            <div className="bg-white p-5 rounded-xl border border-slate-200">
              <p className="text-sm text-slate-500">Tiket Prioritas Critical</p>
              <p className="text-3xl font-bold text-red-600 mt-1">
                {tickets.filter((t) => t.priority === 'critical').length}
              </p>
            </div>
          </div>
        </div>
      </main>
    </RoleGuard>
  );
}
