
'use client';

import { updateAsset } from '@/app/(dashboard)/assets/actions';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import type { Asset } from '@/app/(dashboard)/assets/queries';
import { useActionState } from 'react';

export function EditAssetForm({ asset }: { asset: Asset }) {
  const update = updateAsset.bind(null, asset.id);
  const [state, formAction, pending] = useActionState(update, undefined);

  return (
    <form action={formAction} className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="name">Name</Label>
        <Input
          id="name"
          name="name"
          defaultValue={asset.name}
          required
          maxLength={255}
        />
      </div>

      <div className="space-y-2">
        <Label htmlFor="description">Description</Label>
        <Textarea
          id="description"
          name="description"
          defaultValue={asset.description ?? ''}
          rows={4}
        />
      </div>

      {state?.error && (
        <p role="alert" className="text-sm text-destructive">
          {state.error}
        </p>
      )}

      <Button type="submit" disabled={pending}>
        {pending ? 'Saving...' : 'Save changes'}
      </Button>
    </form>
  );
}
