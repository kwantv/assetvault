import { Button, buttonVariants } from '@/components/ui/button';
import { getAssets } from '@/app/(dashboard)/assets/queries';
import { requireUser } from '@/lib/dal';
import Link from 'next/link';
import { Suspense } from 'react';
import { AssetGrid } from './components/grid';
import { AssetFilters } from './components/filters';
import { UploadForm } from './components/upload-form';

type SearchParams = {
  page?: string;
  limit?: string;
  search?: string;
  sort?: string;
};

const sorts = ['newest', 'oldest', 'name', 'largest', 'smallest'] as const;
type Sort = (typeof sorts)[number];

function parsePage(value?: string) {
  const page = Number(value);
  return Number.isInteger(page) && page > 0 ? page : 1;
}

function parseSort(value?: string): Sort {
  return sorts.includes(value as Sort) ? (value as Sort) : 'newest';
}

function pageHref(page: number, search: string, sort: Sort) {
  const params = new URLSearchParams({
    page: String(page),
    limit: '20',
    sort,
  });

  if (search) params.set('search', search);

  return `/assets?${params.toString()}`;
}

async function AssetLibrary({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  await requireUser();

  const params = await searchParams;
  const page = parsePage(params.page);
  const limit = 20;
  const search = params.search?.trim() ?? '';
  const sort = parseSort(params.sort);

  const result = await getAssets({ page, limit, search, sort });

  return (
    <main className="container mx-auto space-y-8 py-10">
      <div>
        <h1 className="text-3xl font-semibold">Asset library</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Manage and preview your 3D assets.
        </p>
      </div>

      <UploadForm />

      <section className="space-y-5">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h2 className="text-xl font-semibold">Your assets</h2>
            <p className="text-sm text-muted-foreground">
              {result.total} assets
            </p>
          </div>

          <AssetFilters
            search={search}
            sort={sort}
            limit={limit}
          />
        </div>

        <AssetGrid assets={result.items} />

        <div className="flex gap-2">
          {result.page > 1 ? (
              <Link className={buttonVariants({variant: "outline"})} href={pageHref(result.page - 1, search, sort)}>
                Previous
              </Link>
          ) : (
            <Button variant="outline" disabled>
              Previous
            </Button>
          )}

          {result.page < result.total_pages ? (
              <Link className={buttonVariants({variant: "outline"})} href={pageHref(result.page + 1, search, sort)}>
                Next
              </Link>
          ) : (
            <Button variant="outline" disabled>
              Next
            </Button>
          )}
        </div>
      </section>
    </main>
  );
}

export default function AssetsPage({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  return (
    <Suspense
      fallback={
        <div className="container mx-auto py-10">Loading assets...</div>
      }
    >
      <AssetLibrary searchParams={searchParams} />
    </Suspense>
  );
}
