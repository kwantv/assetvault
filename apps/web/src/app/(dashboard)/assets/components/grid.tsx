import { AssetCard } from './card';
import type { Asset } from '@/app/(dashboard)/assets/queries';

export function AssetGrid({ assets }: { assets: Asset[] }) {
  const items = assets ?? []

  if (items.length === 0) {
    return (
      <div className="flex min-h-64 flex-col items-center justify-center rounded-lg border border-dashed text-center">
        <h2 className="font-medium">Your library is empty</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Upload your first GLB model to get started.
        </p>
      </div>
    );
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      {items.map((asset) => (
        <AssetCard key={asset.id} asset={asset} />
      ))}
    </div>
  );
}
