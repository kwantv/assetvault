'use client';

import { useEffect, useState, useTransition, type SubmitEvent } from 'react';
import { useRouter } from 'next/navigation';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

type Props = {
  search: string;
  sort: string;
  limit: number;
};

const DEBOUNCE_MS = 300;

export function AssetFilters({ search: urlSearch, sort: urlSort, limit }: Props) {
  const router = useRouter();
  const [isPending, startTransition] = useTransition();

  const [search, setSearch] = useState(urlSearch);
  const [sort, setSort] = useState(urlSort);

  function apply(nextSearch: string, nextSort: string) {
    // page is omitted on purpose so any filter change resets to page 1
    const params = new URLSearchParams({ limit: String(limit), sort: nextSort });
    const q = nextSearch.trim();
    if (q) params.set('search', q);

    startTransition(() => {
      router.replace(`/assets?${params.toString()}`);
    });
  }

  // Debounced search. Skips when the value already matches the URL,
  // which also covers first mount and the re-render after navigation.
  useEffect(() => {
    if (search.trim() === urlSearch) return;
    const t = setTimeout(() => apply(search, sort), DEBOUNCE_MS);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [search, urlSearch]);

  // Enter applies immediately instead of waiting for the debounce
  function onSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    apply(search, sort);
  }

  function onClear() {
    setSearch('');
    setSort('newest');
    apply('', 'newest');
  }

  const isFiltered = search.trim() !== '' || sort !== 'newest';

  return (
    <form
      onSubmit={onSubmit}
      role="search"
      className="flex flex-wrap items-center gap-2"
    >
      {isFiltered && (
        <Button type="button" variant="ghost" onClick={onClear}>
          Clear
        </Button>
      )}

      {isPending && (
        <span className="text-sm text-muted-foreground" aria-live="polite">
          Updating...
        </span>
      )}

      <Input
        name="search"
        type="search"
        placeholder="Search assets..."
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        className="w-full sm:w-56"
      />

      <select
        name="sort"
        value={sort}
        onChange={(e) => {
          setSort(e.target.value);
          apply(search, e.target.value);
        }}
        className="h-10 rounded-md border bg-background px-3 text-sm"
      >
        <option value="newest">Newest</option>
        <option value="oldest">Oldest</option>
        <option value="name">Name</option>
        <option value="largest">Largest</option>
        <option value="smallest">Smallest</option>
      </select>
    </form>
  );
}
