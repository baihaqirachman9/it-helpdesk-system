'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';

interface RoleGuardProps {
  allowedRoles: ('employee' | 'agent' | 'admin')[];
  children: React.ReactNode;
}

export default function RoleGuard({ allowedRoles, children }: RoleGuardProps) {
  const router = useRouter();
  const [authorized, setAuthorized] = useState(false);

  useEffect(() => {
    const token = localStorage.getItem('token');
    const savedUser = localStorage.getItem('user');

    // 1. Jika belum login, lempar ke /login
    if (!token || !savedUser) {
      router.replace('/login');
      return;
    }

    const user = JSON.parse(savedUser);

    // 2. Jika role tidak sesuai izin halaman ini, lempar ke halaman miliknya
    if (!allowedRoles.includes(user.role)) {
      router.replace(`/${user.role}`);
      return;
    }

    // 3. Jika lolos semua cek, izinkan halaman tampil
    setAuthorized(true);
  }, [allowedRoles, router]);

  if (!authorized) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-slate-50 text-slate-500">
        Memeriksa hak akses...
      </div>
    );
  }

  return <>{children}</>;
}
