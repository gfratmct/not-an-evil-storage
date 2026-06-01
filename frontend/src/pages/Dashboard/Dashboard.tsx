import { Component, createResource, Show } from 'solid-js';
import { A } from '@solidjs/router';
import { Header } from '~/components/organisms/Header';
import { FileList } from '~/components/organisms/FileList';
import { UploadPanel } from '~/components/organisms/UploadPanel';
import { Button } from '~/components/atoms/Button';
import { filesApi } from '~/api';

export const Dashboard: Component = () => {
  const [data, { refetch }] = createResource(() => filesApi.list());

  const recentFiles = () => {
    const files = data()?.files ?? [];
    return [...files]
      .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
      .slice(0, 6);
  };

  return (
    <>
      <Header
        title="Dashboard"
        description="Your private, local-first cloud storage."
        actions={
          <A href="/files">
            <Button variant="secondary" size="sm">View all files</Button>
          </A>
        }
      />

      <div class="grid flex-1 grid-cols-1 gap-6 p-6 lg:grid-cols-2">
        {/* Upload */}
        <section>
          <h2 class="mb-3 text-sm font-semibold text-zinc-300">Upload</h2>
          <UploadPanel onUploaded={refetch} />
        </section>

        {/* Recent files */}
        <section>
          <h2 class="mb-3 text-sm font-semibold text-zinc-300">
            Recent files
            <Show when={data()?.files?.length}>
              <span class="ml-2 text-zinc-500">({data()!.files.length} total)</span>
            </Show>
          </h2>
          <FileList
            files={recentFiles()}
            loading={data.loading}
            onDownload={async (id, name) => {
              const { downloadBlob } = await import('~/utils');
              const blob = await filesApi.download(id);
              downloadBlob(blob, name);
            }}
          />
        </section>
      </div>
    </>
  );
};
