'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import RoleGuard from '@/components/RoleGuard';
import { Ticket } from '@/types/ticket';

export default function AgentPage() {
  const router = useRouter();
  const [userName, setUserName] = useState('');
  const [tickets, setTickets] = useState<Ticket[]>([]);

  const handleLogout = () => {
    localStorage.clear();
    router.push('/login');
  };

  useEffect(() => {
    const savedUser = localStorage.getItem('user');
    const token = localStorage.getItem('token');
    if (savedUser) setUserName(JSON.parse(savedUser).name);
    if (!token) return;

    fetch('http://localhost:8080/api/v1/tickets', {
      headers: { Authorization: `Bearer ${token}` },
    })
      .then((res) => (res.ok ? res.json() : []))
      .then((data) => setTickets(data));
  }, []);

  return (
    <RoleGuard allowedRoles={['agent']}>
      <main className="min-h-screen bg-slate-50 p-8 text-slate-800">
        <div className="max-w-6xl mx-auto space-y-6">
          <header className="border-b pb-4 flex justify-between items-center">
            <div>
              <h1 className="text-2xl font-bold text-indigo-900">Workspace Teknisi IT (Agent)</h1>
              <p className="text-sm text-slate-500">Selamat bertugas, <b>{userName}</b></p>
            </div>
            <button onClick={handleLogout} className="bg-slate-200 hover:bg-slate-300 px-4 py-2 rounded-lg text-sm font-medium">
              Keluar
            </button>
          </header>

          <section className="bg-white p-6 rounded-xl shadow-sm border border-indigo-100">
            <h2 className="text-lg font-semibold mb-4">Seluruh Antrean Tiket Masuk ({tickets.length})</h2>
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="border-b bg-indigo-50 text-indigo-900">
                  <th className="p-3">Nomor Tiket</th>
                  <th className="p-3">User ID</th>
                  <th className="p-3">Judul Keluhan</th>
                  <th className="p-3">Prioritas</th>
                  <th className="p-3">Status</th>
                  <th className="p-3">Batas SLA</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {tickets.map((t) => (
                  <tr key={t.id} className="hover:bg-slate-50">
                    <td className="p-3 font-mono font-semibold text-indigo-600">{t.ticket_number}</td>
                    <td className="p-3">User #{t.user_id}</td>
                    <td className="p-3">{t.subject}</td>
                    <td className="p-3 uppercase font-semibold">{t.priority}</td>
                    <td className="p-3"><span className="px-2 py-1 rounded-full text-xs bg-amber-100 text-amber-800">{t.status}</span></td>
                    <td className="p-3">{new Date(t.sla_deadline).toLocaleString('id-ID')}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </section>
        </div>
      </main>
    </RoleGuard>
  );
}
