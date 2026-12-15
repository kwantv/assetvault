'use server';

import { revalidatePath } from 'next/cache';
import { goFetch } from '@/lib/go';
import { redirect } from 'next/navigation';
// import { FormState } from '@/lib/types';

export async function uploadAsset(
  _prevState: { error?: string } | undefined,
  formData: FormData,
) {
  const res = await goFetch('/assets', {
    method: 'POST',
    body: formData,
  });

  if (!res.ok) {
    const body = await res.json();
    const msg = body?.msg;

    return {
      error: typeof msg === 'string' ? msg : 'Failed to upload asset.',
    };
  }

  revalidatePath('/assets');
}

export async function updateAsset(
  id: string,
  _prevState: { error?: string } | undefined,
  formData: FormData,
) {
  const res = await goFetch(`/assets/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify({
      name: formData.get('name'),
      description: formData.get('description'),
    }),
  });

  if (!res.ok) {
    const body = await res.json();
    const msg = body?.msg;

    return {
      error: typeof msg === 'string' ? msg : 'Failed to update asset.',
    };
  }

  revalidatePath('/assets');
  revalidatePath(`/assets/${id}`);
}

export async function deleteAsset(id: string) {
  const res = await goFetch(`/assets/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });

  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new Error(
      typeof body?.msg === 'string'
        ? body.msg
        : 'Failed to delete asset.',
    );
  }

  revalidatePath('/assets');
  redirect('/assets');
}
