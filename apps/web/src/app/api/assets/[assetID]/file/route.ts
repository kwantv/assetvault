import { goFetch } from "@/lib/go";

export async function GET(_req: Request, { params }: { params: Promise<{ assetID: string }> }) {
  const { assetID } = await params;
  const res = await goFetch(`/assets/${encodeURIComponent(assetID)}/file`)

  if (!res.ok) {
    return Response.json(
      { msg: "Failed to download asset" },
      {status: res.status}
    )
  }

  const headers = new Headers();

  for (const name of ['content-type', 'content-disposition', 'content-length', 'x-content-type-options' ]) {
    const value = res.headers.get(name)
    if (value) headers.set(name, value)
  }

  return new Response(res.body, {
    status: res.status,
    headers,
  })
}
