'use client';

import { useActionState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { uploadAsset } from '@/app/(dashboard)/assets/actions';

export function UploadForm() {
  const [state, action, pending] = useActionState(uploadAsset, undefined);

  return (
    <form action={action} className="flex flex-col gap-4">
      <div className="grid gap-2">
        <Label htmlFor="name">Asset name</Label>
        <Input
          id="name"
          name="name"
          placeholder="My 3D model"
          required
        />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="description">Description</Label>
        <Input
          id="description"
          name="description"
          placeholder="Optional description"
        />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="file">GLB file</Label>
        <Input
          id="file"
          name="file"
          type="file"
          accept=".glb,model/gltf-binary"
          required
        />
        <p className="text-xs text-muted-foreground">
          GLB format only. Maximum file size: 100 MiB.
        </p>
      </div>

      {state?.error && (
        <p role="alert" className="text-sm text-destructive">
          {state.error}
        </p>
      )}

      <div>
        <Button type="submit" disabled={pending}>
          {pending ? 'Uploading...' : 'Upload asset'}
        </Button>
      </div>
    </form>
  );
}
