import { redirect } from 'next/navigation';
import { getUser } from '@/lib/dal';
import { LoginForm } from './login-form';
import { Suspense } from 'react';


async function Login() {
  const user = await getUser();

  if (user) redirect('/dashboard');

  return (
    <main>
      <h1>Sign in</h1>
      <LoginForm />
    </main>
  );
}

export default function Page() {
  return <Suspense fallback={<p>Loading...</p>}>
    <Login />
  </Suspense>
}
