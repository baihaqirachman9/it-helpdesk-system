'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';

export default function HomeRedirect() {
  const router = useRouter();

  useEffect(() => {
    const token = localStorage.getItem('token');
    const savedUser = localStorage.getItem('user');

    if (!token || !savedUser) {
      router.replace('/login');
      return;
    }

    try {
      const user = JSON.parse(savedUser);
      const validRoles = ['employee', 'agent', 'admin'];

      if (validRoles.includes(user.role)) {
        router.replace(`/${user.role}`);
      } else {
        localStorage.clear();
        router.replace('/login');
      }
    } catch {
      // Jika data localStorage rusak, bersihkan dan minta login ulang
      localStorage.clear();
      router.replace('/login');
    }
  }, [router]);

  return (
    <main className="min-h-screen flex items-center justify-center bg-slate-50 text-slate-500">
      Mengalihkan ke halaman Anda...
    </main>
  );
}
