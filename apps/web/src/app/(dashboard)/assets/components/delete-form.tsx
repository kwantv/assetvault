'use client';

import { deleteAsset } from '@/app/(dashboard)/assets/actions';
import { Button } from '@/components/ui/button';
import { Trash2 } from 'lucide-react';

export function DeleteAssetButton({ id }: { id: string }) {
  const action = deleteAsset.bind(null, id);

  return (
    <form
      action={action}
      onSubmit={(event) => {
        if (!window.confirm('Permanently delete this asset?')) {
          event.preventDefault();
        }
      }}
    >
      <Button type="submit" variant="destructive">
        <Trash2 className="mr-2 size-4" />
        Delete asset
      </Button>
    </form>
  );
}
