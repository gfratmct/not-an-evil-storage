import { Component, createSignal, For, Show } from 'solid-js';
import { A, useSearchParams } from '@solidjs/router';
import { Header } from '~/components/organisms/Header';
import { SearchBar } from '~/components/molecules/SearchBar';
import { EmptyState } from '~/components/molecules/EmptyState';
import { AlertBanner } from '~/components/molecules/AlertBanner';
import { Badge } from '~/components/atoms/Badge';
import { Spinner } from '~/components/atoms/Spinner';
import { Icon, SearchIcon } from '~/components/atoms/Icon';
import { vectorsApi, ApiError } from '~/api';
import type { SearchResult } from '~/types';

export const Search: Component = () => {
  const [params, setParams] = useSearchParams<{ q?: string }>();
  const [results, setResults] = createSignal<SearchResult[]>([]);
  const [loading, setLoading] = createSignal(false);
  const [error, setError] = createSignal<string | null>(null);
  const [searched, setSearched] = createSignal(false);
  let abortController: AbortController | null = null;

  async function doSearch(q: string) {
    setParams({ q: q || undefined });
    if (!q.trim()) {
      setResults([]);
      setSearched(false);
      return;
    }

    abortController?.abort();
    abortController = new AbortController();
    setLoading(true);
    setError(null);
    setSearched(true);

    try {
      const data = await vectorsApi.search(q, 20, abortController.signal);
      setResults(data.results ?? []);
    } catch (err) {
      if (err instanceof Error && err.name === 'AbortError') return;
      setError(err instanceof ApiError ? err.message : 'Search failed.');
      setResults([]);
    } finally {
      setLoading(false);
    }
  }

  // Run initial search from URL params
  if (params.q) doSearch(params.q);

  return (
    <>
      <Header
        title="Semantic Search"
        description="Search by meaning — not just file name."
      />

      <div class="flex flex-col gap-4 p-6">
        <SearchBar
          placeholder="Search your files by content or meaning…"
          initialValue={params.q ?? ''}
          debounceMs={600}
          onSearch={doSearch}
        />

        <Show when={error()}>
          <AlertBanner variant="error" onDismiss={() => setError(null)}>
            {error()!}
          </AlertBanner>
        </Show>

        <Show when={loading()}>
          <div class="flex justify-center py-12">
            <Spinner size="lg" class="text-indigo-400" />
          </div>
        </Show>

        <Show when={!loading() && searched() && results().length === 0 && !error()}>
          <EmptyState
            icon={<Icon size="xl"><SearchIcon /></Icon>}
            title="No results found"
            description="Try different keywords or upload more files."
          />
        </Show>

        <Show when={!loading() && results().length > 0}>
          <p class="text-xs text-zinc-500">{results().length} results</p>
          <div class="flex flex-col gap-2">
            <For each={results()}>
              {(result) => (
                <A
                  href={`/files/${result.document_id}`}
                  class="flex flex-col gap-1.5 rounded-xl border border-zinc-800 bg-zinc-900
                    px-4 py-3 transition-colors hover:border-zinc-600"
                >
                  <div class="flex items-center justify-between gap-2">
                    <span class="truncate text-sm font-medium text-zinc-200">
                      {result.file_name}
                    </span>
                    <Show when={result.score !== undefined}>
                      <Badge variant="info" class="shrink-0">
                        {`${(result.score! * 100).toFixed(0)}%`}
                      </Badge>
                    </Show>
                  </div>
                  <p class="line-clamp-3 text-xs leading-relaxed text-zinc-500">
                    {result.content}
                  </p>
                </A>
              )}
            </For>
          </div>
        </Show>

        <Show when={!searched() && !loading()}>
          <EmptyState
            icon={<Icon size="xl"><SearchIcon /></Icon>}
            title="Start searching"
            description="Type a query above to semantically search your indexed files."
          />
        </Show>
      </div>
    </>
  );
};
