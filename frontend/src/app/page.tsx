'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { Ticket } from '@/types/ticket';

interface UserInfo {
  id: number;
  name: string;
  email: string;
  role: 'employee' | 'agent' | 'admin';
}

export default function HelpdeskDashboard() {
  const router = useRouter();
  const [user, setUser] = useState<UserInfo | null>(null);
  const [tickets, setTickets] = useState<Ticket[]>([]);
  const [subject, setSubject] = useState('');
  const [description, setDescription] = useState('');
  const [categoryId, setCategoryId] = useState(1);
  const [priority, setPriority] = useState<'low' | 'medium' | 'high' | 'critical'>('low');
  const [loading, setLoading] = useState(false);

  const handleLogout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    router.push('/login');
  };

  const fetchTickets = async (token: string) => {
    try {
      const res = await fetch('http://localhost:8080/api/v1/tickets', {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (res.status === 401) {
        handleLogout();
        return;
      }
      if (res.ok) {
        const data = await res.json();
        setTickets(data);
      }
    } catch (error) {
      console.error('Gagal mengambil data tiket:', error);
    }
  };

  useEffect(() => {
    const token = localStorage.getItem('token');
    const savedUser = localStorage.getItem('user');

    if (!token || !savedUser) {
      router.push('/login');
      return;
    }

    setUser(JSON.parse(savedUser));
    fetchTickets(token);
  }, [router]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const token = localStorage.getItem('token');
    if (!token || !user) return;

    setLoading(true);
    try {
      const res = await fetch('http://localhost:8080/api/v1/tickets', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          user_id: user.id,
          category_id: Number(categoryId),
          subject,
          description,
          priority,
        }),
      });

      if (res.ok) {
        setSubject('');
        setDescription('');
        setPriority('low');
        fetchTickets(token);
        alert('Tiket berhasil diterbitkan!');
      } else {
        const errText = await res.text();
        alert('Gagal: ' + errText);
      }
    } catch (error) {
      alert('Terjadi kesalahan koneksi ke server.');
    } finally {
      setLoading(false);
    }
  };

  if (!user) return <p className="p-8 text-slate-500">Memuat sesi...</p>;

  return (
    <main className="min-h-screen bg-slate-50 p-8 text-slate-800">
      <div className="max-w-5xl mx-auto space-y-8">
        <header className="border-b pb-4 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-slate-900">Portal Layanan & Helpdesk IT</h1>
            <p className="text-sm text-slate-500">
              Halo, <span className="font-semibold text-slate-700">{user.name}</span> — Role:{' '}
              <span className="uppercase px-2 py-0.5 rounded bg-blue-100 text-blue-800 text-xs font-bold">
                {user.role}
              </span>
            </p>
          </div>
          <button
            onClick={handleLogout}
            className="bg-slate-200 hover:bg-slate-300 text-slate-800 text-sm font-medium px-4 py-2 rounded-lg transition self-start"
          >
            Keluar (Logout)
          </button>
        </header>

        {/* Panel RBAC: Hanya tampil untuk Agent & Admin */}
        {(user.role === 'agent' || user.role === 'admin') && (
          <div className="bg-indigo-50 border border-indigo-200 p-4 rounded-xl text-indigo-900 text-sm">
            <strong>Panel Teknisi Aktif:</strong> Anda login sebagai <b>{user.role.toUpperCase()}</b>. Anda memiliki hak akses untuk menangani dan memperbarui status tiket karyawan.
          </div>
        )}

        {/* Formulir Pembuatan Tiket */}
        <section className="bg-white p-6 rounded-xl shadow-sm border border-slate-200">
          <h2 className="text-lg font-semibold mb-4">Buat Tiket Laporan Baru</h2>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium mb-1">Kategori Masalah</label>
                <select
                  value={categoryId}
                  onChange={(e) => setCategoryId(Number(e.target.value))}
                  className="w-full border border-slate-300 rounded-lg p-2.5 bg-white"
                >
                  <option value={1}>Aplikasi & ERP (SLA: 4 Jam)</option>
                  <option value={2}>Jaringan & Wi-Fi (SLA: 2 Jam)</option>
                  <option value={3}>Perangkat Keras (SLA: 8 Jam)</option>
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium mb-1">Tingkat Urgensi (Prioritas)</label>
                <select
                  value={priority}
                  onChange={(e) => setPriority(e.target.value as 'low' | 'medium' | 'high' | 'critical')}
                  className="w-full border border-slate-300 rounded-lg p-2.5 bg-white"
                >
                  <option value="low">Low (Rendah)</option>
                  <option value="medium">Medium (Sedang)</option>
                  <option value="high">High (Tinggi)</option>
                  <option value="critical">Critical (Kritis - SLA dipangkas 50%)</option>
                </select>
              </div>
            </div>

            <div>
              <label className="block text-sm font-medium mb-1">Judul Keluhan</label>
              <input
                type="text"
                required
                placeholder="Contoh: Aplikasi ERP gagal terhubung ke server cetak"
                value={subject}
                onChange={(e) => setSubject(e.target.value)}
                className="w-full border border-slate-300 rounded-lg p-2.5"
              />
            </div>

            <div>
              <label className="block text-sm font-medium mb-1">Deskripsi Kronologi Gangguan</label>
              <textarea
                required
                rows={3}
                placeholder="Jelaskan detail pesan galat yang muncul..."
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                className="w-full border border-slate-300 rounded-lg p-2.5"
              />
            </div>

            <button
              type="submit"
              disabled={loading}
              className="bg-blue-600 hover:bg-blue-700 text-white font-medium px-5 py-2.5 rounded-lg transition disabled:opacity-50"
            >
              {loading ? 'Mengirim...' : 'Kirim Tiket Laporan'}
            </button>
          </form>
        </section>

        {/* Tabel Daftar Tiket */}
        <section className="bg-white p-6 rounded-xl shadow-sm border border-slate-200">
          <h2 className="text-lg font-semibold mb-4">Antrean Tiket Aktif ({tickets.length})</h2>
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b bg-slate-100 text-sm text-slate-600">
                  <th className="p-3">Nomor Tiket</th>
                  <th className="p-3">Judul Keluhan</th>
                  <th className="p-3">Prioritas</th>
                  <th className="p-3">Status</th>
                  <th className="p-3">Batas Waktu (SLA)</th>
                </tr>
              </thead>
              <tbody className="divide-y text-sm">
                {tickets.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="p-4 text-center text-slate-400">
                      Belum ada tiket yang dilaporkan.
                    </td>
                  </tr>
                ) : (
                  tickets.map((t) => (
                    <tr key={t.id} className="hover:bg-slate-50">
                      <td className="p-3 font-mono font-semibold text-blue-600">{t.ticket_number}</td>
                      <td className="p-3">{t.subject}</td>
                      <td className="p-3 uppercase font-semibold">{t.priority}</td>
                      <td className="p-3">
                        <span className="px-2.5 py-1 rounded-full text-xs font-medium bg-amber-100 text-amber-800">
                          {t.status}
                        </span>
                      </td>
                      <td className="p-3 text-slate-600">
                        {new Date(t.sla_deadline).toLocaleString('id-ID')}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </main>
  );
}
