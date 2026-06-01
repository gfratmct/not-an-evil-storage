import { Component, For, Show } from 'solid-js';
import { FileCard } from '~/components/molecules/FileCard';
import { EmptyState } from '~/components/molecules/EmptyState';
import { Spinner } from '~/components/atoms/Spinner';
import { Icon, FilesIcon } from '~/components/atoms/Icon';
import type { FileMetadata } from '~/types';

export interface FileListProps {
  files: FileMetadata[];
  loading?: boolean;
  onDelete?: (id: string) => void;
  onDownload?: (id: string, name: string) => void;
}

export const FileList: Component<FileListProps> = (props) => (
  <Show
    when={!props.loading}
    fallback={
      <div class="flex justify-center py-16">
        <Spinner size="lg" class="text-indigo-500" />
      </div>
    }
  >
    <Show
      when={props.files.length > 0}
      fallback={
        <EmptyState
          icon={<Icon size="xl"><FilesIcon /></Icon>}
          title="No files yet"
          description="Upload your first file to get started."
        />
      }
    >
      <div class="flex flex-col gap-2">
        <For each={props.files}>
          {(file) => (
            <FileCard
              file={file}
              onDelete={props.onDelete}
              onDownload={props.onDownload}
            />
          )}
        </For>
      </div>
    </Show>
  </Show>
);
