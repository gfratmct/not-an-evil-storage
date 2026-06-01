import { Component, Show } from 'solid-js';
import { A } from '@solidjs/router';
import { Badge } from '~/components/atoms/Badge';
import { Button } from '~/components/atoms/Button';
import { Icon, TrashIcon, DownloadIcon, FilesIcon, ImageIcon, VideoIcon } from '~/components/atoms/Icon';
import { formatBytes, formatDate } from '~/utils';
import type { FileMetadata, FileCategory } from '~/types';
import { getFileCategory } from '~/types';

export interface FileCardProps {
  file: FileMetadata;
  onDelete?: (id: string) => void;
  onDownload?: (id: string, name: string) => void;
}

function CategoryIcon(props: { category: FileCategory }) {
  return (
    <Icon size="lg" class="text-zinc-400">
      <Show when={props.category === 'image'} fallback={
        <Show when={props.category === 'video'} fallback={<FilesIcon />}>
          <VideoIcon />
        </Show>
      }>
        <ImageIcon />
      </Show>
    </Icon>
  );
}

export const FileCard: Component<FileCardProps> = (props) => {
  const category = () => getFileCategory(props.file.mime_type);

  return (
    <div class="group flex items-start gap-3 rounded-xl border border-zinc-800 bg-zinc-900
      p-4 transition-colors hover:border-zinc-700">
      {/* Icon */}
      <div class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-zinc-800">
        <CategoryIcon category={category()} />
      </div>

      {/* Info */}
      <div class="min-w-0 flex-1">
        <A
          href={`/files/${props.file.id}`}
          class="block truncate text-sm font-medium text-zinc-100 hover:text-indigo-400 transition-colors"
        >
          {props.file.name}
        </A>
        <p class="mt-0.5 text-xs text-zinc-500">
          {formatBytes(props.file.size)} · {formatDate(props.file.created_at)}
        </p>
        <div class="mt-1.5 flex items-center gap-1.5">
          <Badge variant={props.file.indexed ? 'success' : 'warning'}>
            {props.file.indexed ? 'indexed' : 'pending'}
          </Badge>
          <Badge variant="default">{props.file.mime_type.split('/')[0]}</Badge>
        </div>
      </div>

      {/* Actions */}
      <div class="flex shrink-0 gap-1 opacity-0 transition-opacity group-hover:opacity-100">
        <Show when={props.onDownload}>
          <Button
            variant="ghost"
            size="sm"
            title="Download"
            onClick={() => props.onDownload!(props.file.id, props.file.name)}
          >
            <Icon size="sm"><DownloadIcon /></Icon>
          </Button>
        </Show>
        <Show when={props.onDelete}>
          <Button
            variant="ghost"
            size="sm"
            title="Delete"
            class="text-red-400 hover:text-red-300"
            onClick={() => props.onDelete!(props.file.id)}
          >
            <Icon size="sm"><TrashIcon /></Icon>
          </Button>
        </Show>
      </div>
    </div>
  );
};
