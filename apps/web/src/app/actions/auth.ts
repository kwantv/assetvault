'use server';

import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import { goFetch, forwardSetCookies } from '@/lib/go';

export type FormState = { error?: string } | undefined;

export async function loginAction(
  _state: FormState,
  formData: FormData,
): Promise<FormState> {
  const email = formData.get('email')?.toString().trim();
  const password = formData.get('password')?.toString();

  if (!email || !password) {
    return { error: 'Email and password are required.' };
  }

  const res = await goFetch('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });

  if (res.status === 401) {
    return { error: 'Invalid email or password.' };
  }

  if (!res.ok) {
    return { error: 'Unable to sign in. Please try again.' };
  }

  await forwardSetCookies(res);
  redirect('/dashboard');
}

export async function registerAction(
  _state: FormState,
  formData: FormData,
): Promise<FormState> {
  const email = formData.get('email')?.toString().trim();
  const password = formData.get('password')?.toString();

  if (!email || !password) {
    return { error: 'Email and password are required.' };
  }

  if (password.length < 12) {
    return { error: 'Password must be at least 12 characters.' };
  }

  const res = await goFetch('/users', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });

  if (res.status === 409) {
    return { error: 'An account with this email already exists.' };
  }

  if (!res.ok) {
    return { error: 'Unable to create account. Please try again.' };
  }

  redirect('/login?registered=true');
}

export async function logoutAction() {
  const res = await goFetch('/auth/logout', {
    method: 'POST',
  });

  if (!res.ok) throw new Error('Unable to sign out');

  await forwardSetCookies(res);
  redirect('/login');
}
