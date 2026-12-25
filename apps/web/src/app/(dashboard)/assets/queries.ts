import 'server-only'
import { goFetch, goJson } from '@/lib/go';

export type AssetMetadata = {
  format: string;
  version: string;
  generator?: string;
  scene_count: number;
  node_count: number;
  mesh_count: number;
  material_count: number;
  texture_count: number;
  bounds_min?: number[];
  bounds_max?: number[];
  dimensions?: number[];
  main_file?: string;
};

export type Asset = {
  id: string;
  name: string;
  description: string | null;
  file_name: string;
  content_type: string;
  size_bytes: number;
  metadata: AssetMetadata;
  created_at: string;
  updated_at: string;
};

export type AssetList = {
  items: Asset[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
};

export type AssetListParams = {
  page?: number;
  limit?: number;
  search?: string;
  sort?: string;
};

export async function getAssets(params: AssetListParams = {}) {
  const query = new URLSearchParams();

  if (params.page) query.set('page', String(params.page));
  if (params.limit) query.set('limit', String(params.limit));
  if (params.search) query.set('search', params.search);
  if (params.sort) query.set('sort', params.sort);

  const result = await goJson<AssetList>(`/assets?${query.toString()}`);
  return {
    ...result,
    items: result.items ?? []
  }
}

export async function getAsset(id: string): Promise<Asset | null> {
  const res = await goFetch(`/assets/${encodeURIComponent(id)}`);

  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`Failed to get asset: ${res.status}`);

  return res.json();
}
