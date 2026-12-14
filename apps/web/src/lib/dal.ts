import { cache } from 'react';
import { goFetch } from './go';
import { redirect } from 'next/navigation';
import { User } from './types';

export const getUser = cache(async (): Promise<User | null> => {
  const res = await goFetch('/auth/me');

  if (res.status === 401) return null;
  if (!res.ok) throw new Error('Failed to get user');

  return res.json();
})

export async function requireUser() {
  const user = await getUser();
  if (!user) redirect('/login');
  return user;
}
