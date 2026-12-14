
import { Suspense } from 'react';
import Link from 'next/link';
import { requireUser } from '@/lib/dal';
import { getAssets } from '@/lib/assets';
import { Input } from '@/components/ui/input';
import { Button, buttonVariants } from '@/components/ui/button';
import { UploadForm } from './components/upload-form';
import { AssetGrid } from './components/asset-grid';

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

          <form
            action="/assets"
            method="GET"
            className="flex flex-wrap items-center gap-2"
          >
            <Input
              name="search"
              placeholder="Search assets..."
              defaultValue={search}
              className="w-full sm:w-56"
            />

            <input type="hidden" name="limit" value={limit} />

            <select
              name="sort"
              defaultValue={sort}
              className="h-10 rounded-md border bg-background px-3 text-sm"
            >
              <option value="newest">Newest</option>
              <option value="oldest">Oldest</option>
              <option value="name">Name</option>
              <option value="largest">Largest</option>
              <option value="smallest">Smallest</option>
            </select>

            <Button type="submit">Apply</Button>

            {(search || sort !== 'newest') && (
                <Link className={buttonVariants({ variant: 'ghost'})} href="/assets">Clear</Link>
            )}
          </form>
        </div>

        <AssetGrid assets={result.items} />

        {result.total_pages > 1 && (
          <div className="flex items-center justify-between border-t pt-4">
            <p className="text-sm text-muted-foreground">
              Page {result.page} of {result.total_pages}
            </p>

            <div className="flex gap-2">
                <Link
                  className={buttonVariants({ variant: 'outline'})}
                  href={pageHref(result.page - 1, search, sort)}
                  aria-disabled={result.page <= 1}
                  tabIndex={result.page <= 1 ? -1 : undefined}
                >
                  Previous
                </Link>

                <Link
                  className={buttonVariants({ variant: 'outline'})}
                  href={pageHref(result.page + 1, search, sort)}
                  aria-disabled={result.page >= result.total_pages}
                  tabIndex={
                    result.page >= result.total_pages ? -1 : undefined
                  }
                >
                  Next
                </Link>
            </div>
          </div>
        )}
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
