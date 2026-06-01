import { Component, createSignal, For, Show } from 'solid-js';
import { DropZone } from '~/components/molecules/DropZone';
import { AlertBanner } from '~/components/molecules/AlertBanner';
import { Button } from '~/components/atoms/Button';
import { Badge } from '~/components/atoms/Badge';
import { Icon, XIcon, CheckIcon } from '~/components/atoms/Icon';
import { filesApi, vectorsApi } from '~/api';
import { formatBytes } from '~/utils';

interface UploadItem {
  file: File;
  status: 'pending' | 'uploading' | 'done' | 'error';
  error?: string;
  fileId?: string;
}

export interface UploadPanelProps {
  onUploaded?: () => void;
}

export const UploadPanel: Component<UploadPanelProps> = (props) => {
  const [queue, setQueue] = createSignal<UploadItem[]>([]);
  const [globalError, setGlobalError] = createSignal<string | null>(null);

  function addFiles(files: File[]) {
    setQueue((prev) => [
      ...prev,
      ...files.map((f) => ({ file: f, status: 'pending' as const })),
    ]);
  }

  function removeItem(idx: number) {
    setQueue((prev) => prev.filter((_, i) => i !== idx));
  }

  function updateItem(idx: number, patch: Partial<UploadItem>) {
    setQueue((prev) => prev.map((item, i) => (i === idx ? { ...item, ...patch } : item)));
  }

  async function uploadAll() {
    setGlobalError(null);
    const items = queue();
    const pending = items.filter((i) => i.status === 'pending');
    if (!pending.length) return;

    for (let i = 0; i < items.length; i++) {
      if (items[i].status !== 'pending') continue;
      updateItem(i, { status: 'uploading' });
      try {
        const result = await filesApi.upload(items[i].file);
        updateItem(i, { status: 'done', fileId: result.id });
      } catch (err) {
        const msg = err instanceof Error ? err.message : 'Upload failed';
        updateItem(i, { status: 'error', error: msg });
        setGlobalError(`Some files failed to upload.`);
      }
    }

    // Clean up vectors for any previously deleted files (handled per-delete elsewhere)
    // Notify parent to refresh list
    props.onUploaded?.();
  }

  function clearCompleted() {
    setQueue((prev) => prev.filter((i) => i.status !== 'done'));
  }

  const hasPending = () => queue().some((i) => i.status === 'pending');
  const hasItems = () => queue().length > 0;
  const isUploading = () => queue().some((i) => i.status === 'uploading');

  return (
    <div class="flex flex-col gap-4">
      <DropZone onFiles={addFiles} />

      <Show when={globalError()}>
        <AlertBanner variant="error" onDismiss={() => setGlobalError(null)}>
          {globalError()!}
        </AlertBanner>
      </Show>

      <Show when={hasItems()}>
        <div class="flex flex-col gap-2">
          <For each={queue()}>
            {(item, idx) => (
              <div class="flex items-center gap-3 rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2.5">
                {/* Status dot */}
                <span class={`size-2 rounded-full shrink-0 ${
                  item.status === 'done' ? 'bg-emerald-400' :
                  item.status === 'error' ? 'bg-red-400' :
                  item.status === 'uploading' ? 'bg-indigo-400 animate-pulse' :
                  'bg-zinc-600'
                }`} />

                <div class="min-w-0 flex-1">
                  <p class="truncate text-sm text-zinc-200">{item.file.name}</p>
                  <p class="text-xs text-zinc-500">{formatBytes(item.file.size)}</p>
                  <Show when={item.error}>
                    <p class="text-xs text-red-400">{item.error}</p>
                  </Show>
                </div>

                <Badge variant={
                  item.status === 'done' ? 'success' :
                  item.status === 'error' ? 'danger' :
                  item.status === 'uploading' ? 'info' : 'default'
                }>
                  {item.status}
                </Badge>

                <Show when={item.status !== 'uploading'}>
                  <Button variant="ghost" size="sm" onClick={() => removeItem(idx())}>
                    <Icon size="sm"><XIcon /></Icon>
                  </Button>
                </Show>
              </div>
            )}
          </For>
        </div>

        <div class="flex gap-2">
          <Button
            onClick={uploadAll}
            loading={isUploading()}
            disabled={!hasPending()}
            class="flex-1"
          >
            Upload {queue().filter((i) => i.status === 'pending').length} file
            {queue().filter((i) => i.status === 'pending').length !== 1 ? 's' : ''}
          </Button>
          <Button variant="secondary" onClick={clearCompleted}>
            Clear done
          </Button>
        </div>
      </Show>
    </div>
  );
};
