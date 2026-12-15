'use client';

import Link from 'next/link';
import { useActionState } from 'react';
import { registerAction } from '@/app/actions/auth';

export function RegisterForm() {
  const [state, action, pending] = useActionState(registerAction, undefined);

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
        autoComplete="new-password"
        minLength={12}
        required
      />

      {state?.error && <p role="alert">{state.error}</p>}

      <button type="submit" disabled={pending}>
        {pending ? 'Creating account...' : 'Create account'}
      </button>

      <p>
        Already have an account? <Link href="/login">Sign in</Link>
      </p>
    </form>
  );
}
