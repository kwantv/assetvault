import { ArrowLeft, Download } from 'lucide-react';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { Suspense } from 'react';

import { buttonVariants } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { getAsset } from '@/app/(dashboard)/assets/queries';
import { requireUser } from '@/lib/dal';
import { ModelViewer } from '../components/model-viewer';
import { EditAssetForm } from '../components/edit-form';
import { DeleteAssetButton } from '../components/delete-form';

type Props = {
  params: Promise<{ assetID: string }>;
};

export default function AssetPage({ params }: Props) {
  return (
    <Suspense fallback={<p className="text-muted-foreground">Loading asset...</p>}>
      <AssetDetails params={params} />
    </Suspense>
  );
}

async function AssetDetails({ params }: Props) {
  await requireUser();

  const { assetID } = await params;

  const asset = await getAsset(assetID);

  if (!asset) notFound();

  const metadata = asset.metadata;

  const modelURL = metadata.format === 'gltf' && metadata.main_file
    ? `/api/assets/${asset.id}/file/${metadata.main_file.split('/').map(encodeURIComponent).join('/')}`
    : `/api/assets/${asset.id}/file`;

  return (
    <main className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="space-y-2">
            <Link className={buttonVariants({variant: "ghost", size: 'sm'})} href="/assets">
              <ArrowLeft className="mr-2 size-4" />
              Back to library
            </Link>

          <h1 className="text-2xl font-semibold">{asset.name}</h1>
          <p className="text-sm text-muted-foreground">
            {asset.file_name}
          </p>
        </div>

        <Link className={buttonVariants()} href={`/api/assets/${asset.id}/file`} download>
          <Download className="mr-2 size-4" />
          Download
        </Link>
      </div>

      <ModelViewer url={modelURL} assetID={assetID} />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-medium text-muted-foreground">
              File size
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xl font-semibold">
            {(asset.size_bytes / 1024 / 1024).toFixed(2)} MB
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Dimensions
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xl font-semibold">
            {metadata.dimensions?.map((n) => n.toFixed(2)).join(' × ') ?? '—'}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Meshes
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xl font-semibold">
            {metadata.mesh_count}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Materials
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xl font-semibold">
            {metadata.material_count}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Model information</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4 text-sm sm:grid-cols-2">
          <div>
            <p className="text-muted-foreground">Format</p>
            <p>{metadata.format.toUpperCase()} {metadata.version}</p>
          </div>
          <div>
            <p className="text-muted-foreground">Generator</p>
            <p>{metadata.generator || 'Unknown'}</p>
          </div>
          <div>
            <p className="text-muted-foreground">Nodes</p>
            <p>{metadata.node_count}</p>
          </div>
          <div>
            <p className="text-muted-foreground">Textures</p>
            <p>{metadata.texture_count}</p>
          </div>
          <div>
            <p className="text-muted-foreground">Uploaded</p>
            <p>{new Date(asset.created_at).toLocaleString()}</p>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Edit asset</CardTitle>
          <CardDescription>
            Change the asset name and description.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <EditAssetForm asset={asset} />
        </CardContent>
      </Card>

      <div className="flex justify-end">
        <DeleteAssetButton id={asset.id} />
      </div>
    </main>
  );
}
