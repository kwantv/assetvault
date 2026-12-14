'use server';

import { revalidatePath } from 'next/cache';
import { goFetch } from '@/lib/go';
import { redirect } from 'next/navigation';

export type UploadState = {
  error: string | null;
};

export type UpdateState = {
  error: string | null;
};

export async function uploadAsset(
  _prevState: UploadState,
  formData: FormData,
): Promise<UploadState> {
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

  return { error: null };
}

export async function updateAsset(
  id: string,
  _prevState: UpdateState,
  formData: FormData,
): Promise<UpdateState> {
  const res = await goFetch(`/assets/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify({
      name: formData.get('name'),
      description: formData.get('description'),
    }),
  });

  if (!res.ok) {
    const body = await res.json().catch(() => null);
    return {
      error:
        typeof body?.msg === 'string'
          ? body.msg
          : 'Failed to update asset.',
    };
  }

  revalidatePath('/assets');
  revalidatePath(`/assets/${id}`);

  return { error: null };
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
