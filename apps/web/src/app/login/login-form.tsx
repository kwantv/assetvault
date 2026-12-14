'use client';

import Link from 'next/link';
import { useActionState } from 'react';
import { loginAction } from '@/app/actions/auth';

export function LoginForm() {
  const [state, action, pending] = useActionState(loginAction, undefined);

  return (
    <form action={action} className="flex flex-col gap-4">
      <input
        name="email"
        type="email"
        placeholder="Email"
        autoComplete="email"
        required
      />

      <input
        name="password"
        type="password"
        placeholder="Password"
        autoComplete="current-password"
        required
      />

      {state?.error && <p role="alert">{state.error}</p>}

      <button type="submit" disabled={pending}>
        {pending ? 'Signing in...' : 'Sign in'}
      </button>

      <p>
        Don&apos;t have an account? <Link href="/register">Register</Link>
      </p>
    </form>
  );
}
