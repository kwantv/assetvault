
'use client';

import { useActionState } from 'react';
import { useFormStatus } from 'react-dom';
import { updateAsset, type UpdateState } from '@/app/assets/actions';
import type { Asset } from '@/lib/assets';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';

function SubmitButton() {
  const { pending } = useFormStatus();

  return (
    <Button type="submit" disabled={pending}>
      {pending ? 'Saving...' : 'Save changes'}
    </Button>
  );
}

export function EditAssetForm({ asset }: { asset: Asset }) {
  const update = updateAsset.bind(null, asset.id);
  const [state, formAction] = useActionState<UpdateState, FormData>(
    update,
    { error: null },
  );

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

      {state.error && (
        <p role="alert" className="text-sm text-destructive">
          {state.error}
        </p>
      )}

      <SubmitButton />
    </form>
  );
}
