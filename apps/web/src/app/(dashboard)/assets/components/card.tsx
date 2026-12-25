import Link from "next/link";
import { Box, Download, Layers3 } from "lucide-react";
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
} from "@/components/ui/card";
import { buttonVariants } from "@/components/ui/button";
import type { Asset } from "@/app/(dashboard)/assets/queries";
import { cn } from "cn";
import Image from "next/image";

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`;

  return `${(bytes / 1024 ** 3).toFixed(1)} GB`;
}

function formatDimensions(dimensions?: number[]) {
  if (!dimensions || dimensions.length !== 3) return "Unavailable";

  return dimensions.map((value) => Number(value.toFixed(2))).join(" × ");
}

export function AssetCard({ asset }: { asset: Asset }) {
  const metadata = asset.metadata;

  return (
    <Card className="flex flex-col">
      <CardHeader>
        <div className="relative mb-3 flex aspect-video items-center justify-center overflow-hidden rounded-md bg-muted">
          <Box className="size-12 text-muted-foreground" />
          <Image
            src={`/api/assets/${asset.id}/thumbnail`}
            alt={asset.name}
            fill
            unoptimized
            className="object-cover"
          />
        </div>

        <h2 className="truncate font-semibold">
          <Link href={`/assets/${asset.id}`} className="hover:underline">
            {asset.name}
          </Link>
        </h2>
        <p className="truncate text-sm text-muted-foreground">
          {asset.file_name}
        </p>
      </CardHeader>

      <CardContent className="flex-1 space-y-3 text-sm">
        <p className="text-muted-foreground">
          {asset.description || "No description"}
        </p>

        <div className="grid grid-cols-2 gap-3">
          <div>
            <p className="text-muted-foreground">File size</p>
            <p className="font-medium">{formatBytes(asset.size_bytes)}</p>
          </div>

          <div>
            <p className="text-muted-foreground">Dimensions</p>
            <p className="font-medium">
              {formatDimensions(metadata?.dimensions)}
            </p>
          </div>

          <div>
            <p className="text-muted-foreground">Meshes</p>
            <p className="font-medium">{metadata?.mesh_count ?? 0}</p>
          </div>

          <div>
            <p className="text-muted-foreground">Materials</p>
            <p className="font-medium">{metadata?.material_count ?? 0}</p>
          </div>
        </div>

        <div className="flex items-center gap-2 text-xs text-muted-foreground">
          <Layers3 className="size-3.5" />
          <span>GLB {metadata?.version ?? ""}</span>
          <span>·</span>
          <span>{new Date(asset.created_at).toLocaleDateString()}</span>
        </div>
      </CardContent>

      <CardFooter>
        <Link
          href={`/api/assets/${asset.id}/file`}
          className={cn(buttonVariants({ variant: "outline" }), "w-full")}
          download
        >
          <Download className="mr-2 size-4" />
          Download
        </Link>
      </CardFooter>
    </Card>
  );
}
