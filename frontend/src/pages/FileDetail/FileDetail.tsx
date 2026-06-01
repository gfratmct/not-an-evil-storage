import { Component, createResource, createSignal, Show } from 'solid-js';
import { useParams, A } from '@solidjs/router';
import { Header } from '~/components/organisms/Header';
import { AlertBanner } from '~/components/molecules/AlertBanner';
import { Badge } from '~/components/atoms/Badge';
import { Button } from '~/components/atoms/Button';
import { Spinner } from '~/components/atoms/Spinner';
import { Icon, DownloadIcon, TrashIcon } from '~/components/atoms/Icon';
import { filesApi, vectorsApi, ApiError } from '~/api';
import { formatBytes, formatDateTime, downloadBlob } from '~/utils';
import { getFileCategory } from '~/types';
import { useNavigate } from '@solidjs/router';

export const FileDetail: Component = () => {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [deleteError, setDeleteError] = createSignal<string | null>(null);
  const [deleting, setDeleting] = createSignal(false);

  const [file, { refetch }] = createResource(() => filesApi.get(params.id));

  const category = () => (file() ? getFileCategory(file()!.mime_type) : 'other');

  // Lazy-load preview data only when needed
  const [preview] = createResource(
    () => (file() && (category() === 'image' || category() === 'video') ? params.id : null),
    (id) =>
      category() === 'video'
        ? filesApi.getFrame(id).then((r) => ({ data: r.data, mimeType: 'image/jpeg' }))
        : filesApi.getBase64(id).then((r) => ({ data: r.data, mimeType: r.mime_type })),
  );

  const [textContent] = createResource(
    () => (file() && category() === 'text' ? params.id : null),
    (id) => filesApi.getContent(id).then((r) => r.content),
  );

  async function handleDownload() {
    if (!file()) return;
    const blob = await filesApi.download(params.id);
    downloadBlob(blob, file()!.name);
  }

  async function handleDelete() {
    setDeleting(true);
    setDeleteError(null);
    try {
      await filesApi.remove(params.id);
      try { await vectorsApi.deleteDocument(params.id); } catch { /* not indexed yet */ }
      navigate('/files', { replace: true });
    } catch (err) {
      setDeleteError(err instanceof ApiError ? err.message : 'Failed to delete.');
      setDeleting(false);
    }
  }

  return (
    <>
      <Show when={file()} fallback={
        <div class="flex flex-1 items-center justify-center">
          <Show when={file.loading} fallback={<p class="text-zinc-400">File not found.</p>}>
            <Spinner size="lg" class="text-indigo-400" />
          </Show>
        </div>
      }>
        {(f) => (
          <>
            <Header
              title={f().name}
              description={`${formatBytes(f().size)} · ${f().mime_type} · uploaded ${formatDateTime(f().created_at)}`}
              actions={
                <div class="flex gap-2">
                  <Button variant="secondary" size="sm" onClick={handleDownload}>
                    <Icon size="sm"><DownloadIcon /></Icon>
                    Download
                  </Button>
                  <Button variant="danger" size="sm" loading={deleting()} onClick={handleDelete}>
                    <Icon size="sm"><TrashIcon /></Icon>
                    Delete
                  </Button>
                </div>
              }
            />

            <div class="flex flex-col gap-6 p-6">
              <Show when={deleteError()}>
                <AlertBanner variant="error" onDismiss={() => setDeleteError(null)}>
                  {deleteError()!}
                </AlertBanner>
              </Show>

              {/* Metadata */}
              <section class="rounded-xl border border-zinc-800 bg-zinc-900 px-5 py-4">
                <p class="mb-3 text-xs font-semibold uppercase tracking-widest text-zinc-500">
                  Metadata
                </p>
                <dl class="grid grid-cols-2 gap-x-6 gap-y-2 text-sm sm:grid-cols-3">
                  <MetaItem label="ID" value={f().id} />
                  <MetaItem label="Size" value={formatBytes(f().size)} />
                  <MetaItem label="Type" value={f().mime_type} />
                  <MetaItem label="Uploaded" value={formatDateTime(f().created_at)} />
                  <div class="col-span-full flex items-center gap-2">
                    <dt class="text-zinc-500">Indexed</dt>
                    <Badge variant={f().indexed ? 'success' : 'warning'}>
                      {f().indexed ? 'indexed' : 'pending'}
                    </Badge>
                    <Show when={!f().indexed}>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={async () => {
                          await filesApi.setIndexed(params.id, true);
                          refetch();
                        }}
                      >
                        Mark indexed
                      </Button>
                    </Show>
                  </div>
                </dl>
              </section>

              {/* Image / video preview */}
              <Show when={category() === 'image' || category() === 'video'}>
                <section>
                  <p class="mb-3 text-xs font-semibold uppercase tracking-widest text-zinc-500">
                    {category() === 'video' ? 'Video frame preview' : 'Preview'}
                  </p>
                  <Show
                    when={!preview.loading && preview()?.data}
                    fallback={
                      <div class="flex justify-center py-8">
                        <Spinner class="text-indigo-400" />
                      </div>
                    }
                  >
                    <img
                      src={`data:${preview()!.mimeType};base64,${preview()!.data}`}
                      alt={f().name}
                      class="max-h-96 rounded-xl border border-zinc-800 object-contain"
                    />
                  </Show>
                </section>
              </Show>

              {/* Text content */}
              <Show when={category() === 'text'}>
                <section>
                  <p class="mb-3 text-xs font-semibold uppercase tracking-widest text-zinc-500">
                    Content
                  </p>
                  <Show
                    when={!textContent.loading && textContent()}
                    fallback={<Spinner class="text-indigo-400" />}
                  >
                    <pre class="max-h-96 overflow-auto rounded-xl border border-zinc-800 bg-zinc-900
                      p-4 font-mono text-xs leading-relaxed text-zinc-300 whitespace-pre-wrap">
                      {textContent()}
                    </pre>
                  </Show>
                </section>
              </Show>

              {/* Back link */}
              <A href="/files" class="text-sm text-indigo-400 hover:underline">
                ← Back to files
              </A>
            </div>
          </>
        )}
      </Show>
    </>
  );
};

function MetaItem(props: { label: string; value: string }) {
  return (
    <div class="flex flex-col gap-0.5">
      <dt class="text-xs text-zinc-500">{props.label}</dt>
      <dd class="truncate font-mono text-xs text-zinc-200">{props.value}</dd>
    </div>
  );
}
