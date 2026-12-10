import { redirect } from 'next/navigation';
import { getUser } from '@/lib/dal';
import { RegisterForm } from './register-form';
import { Suspense } from 'react';

async function Register() {
  const user = await getUser();

  if (user) redirect('/dashboard');

  return (
    <main>
      <h1>Create account</h1>
      <RegisterForm />
    </main>
  );
}

export default function Page() {
  return (
    <Suspense fallback={<p>Loading...</p>}>
      <Register />
    </Suspense>
  );
}
