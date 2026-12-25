
import { goFetch } from '@/lib/go';

type Props = {params: Promise<{ assetID: string }>};

export async function GET(_req: Request, { params }: Props) {
  const { assetID } = await params;

  const res = await goFetch(`/assets/${encodeURIComponent(assetID)}/thumbnail`);

  const headers = new Headers();

  for (const name of ['content-type', 'cache-control', 'x-content-type-options']) {
    const value = res.headers.get(name);
    if (value) headers.set(name, value);
  }

  return new Response(res.body, {
    status: res.status,
    headers,
  });
}

export async function HEAD(_req: Request, { params }: Props) {
  const { assetID } = await params;

  const res = await goFetch(`/assets/${encodeURIComponent(assetID)}/thumbnail`, { method: 'HEAD' });

  const headers = new Headers();

  for (const name of ['content-type', 'cache-control']) {
    const value = res.headers.get(name);
    if (value) headers.set(name, value);
  }

  return new Response(null, {
    status: res.status,
    headers,
  });
}
