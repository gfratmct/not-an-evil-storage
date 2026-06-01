import { Component, createResource, createSignal, Show } from 'solid-js';
import { useSearchParams } from '@solidjs/router';
import { Header } from '~/components/organisms/Header';
import { FileList } from '~/components/organisms/FileList';
import { UploadPanel } from '~/components/organisms/UploadPanel';
import { SearchBar } from '~/components/molecules/SearchBar';
import { AlertBanner } from '~/components/molecules/AlertBanner';
import { Button } from '~/components/atoms/Button';
import { filesApi, vectorsApi, ApiError } from '~/api';
import { downloadBlob } from '~/utils';

export const Files: Component = () => {
  const [params, setParams] = useSearchParams<{ q?: string }>();
  const [showUpload, setShowUpload] = createSignal(false);
  const [deleteError, setDeleteError] = createSignal<string | null>(null);

  const query = () => params.q ?? '';

  const [data, { refetch }] = createResource(
    query,
    (q) => (q ? filesApi.search(q) : filesApi.list()),
  );

  async function handleDelete(id: string) {
    setDeleteError(null);
    try {
      await filesApi.remove(id);
      // Also remove vectors so semantic search stays clean
      try { await vectorsApi.deleteDocument(id); } catch { /* not indexed yet */ }
      refetch();
    } catch (err) {
      setDeleteError(err instanceof ApiError ? err.message : 'Failed to delete.');
    }
  }

  async function handleDownload(id: string, name: string) {
    const blob = await filesApi.download(id);
    downloadBlob(blob, name);
  }

  return (
    <>
      <Header
        title="Files"
        description="Browse, search, upload and manage your files."
        actions={
          <Button size="sm" onClick={() => setShowUpload((v) => !v)}>
            {showUpload() ? 'Hide upload' : '+ Upload'}
          </Button>
        }
      />

      <div class="flex flex-col gap-4 p-6">
        <Show when={showUpload()}>
          <UploadPanel onUploaded={() => { refetch(); setShowUpload(false); }} />
        </Show>

        <SearchBar
          placeholder="Search by file name…"
          initialValue={query()}
          onSearch={(q) => setParams({ q: q || undefined })}
        />

        <Show when={deleteError()}>
          <AlertBanner variant="error" onDismiss={() => setDeleteError(null)}>
            {deleteError()!}
          </AlertBanner>
        </Show>

        <FileList
          files={data()?.files ?? []}
          loading={data.loading}
          onDelete={handleDelete}
          onDownload={handleDownload}
        />
      </div>
    </>
  );
};
