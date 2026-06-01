import { Component, createSignal, JSX, Show } from 'solid-js';
import { Icon, UploadIcon } from '~/components/atoms/Icon';

export interface DropZoneProps {
  accept?: string;
  multiple?: boolean;
  maxSizeMb?: number;
  onFiles: (files: File[]) => void;
  class?: string;
  children?: JSX.Element;
}

export const DropZone: Component<DropZoneProps> = (props) => {
  const [isDragging, setIsDragging] = createSignal(false);
  const [error, setError] = createSignal<string | null>(null);
  let inputRef!: HTMLInputElement;

  function validateFiles(files: FileList | null): File[] {
    if (!files) return [];
    const maxBytes = (props.maxSizeMb ?? 500) * 1024 * 1024;
    const valid: File[] = [];
    for (const file of Array.from(files)) {
      if (file.size > maxBytes) {
        setError(`"${file.name}" exceeds ${props.maxSizeMb ?? 500} MB limit.`);
        return [];
      }
      valid.push(file);
    }
    setError(null);
    return valid;
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    setIsDragging(false);
    const files = validateFiles(e.dataTransfer?.files ?? null);
    if (files.length) props.onFiles(files);
  }

  function handleChange(e: Event) {
    const files = validateFiles((e.currentTarget as HTMLInputElement).files);
    if (files.length) props.onFiles(files);
    inputRef.value = '';
  }

  return (
    <div class={props.class}>
      <button
        type="button"
        onClick={() => inputRef.click()}
        onDragOver={(e) => { e.preventDefault(); setIsDragging(true); }}
        onDragLeave={() => setIsDragging(false)}
        onDrop={handleDrop}
        class={`flex w-full flex-col items-center justify-center gap-3 rounded-xl border-2 border-dashed
          px-6 py-10 text-center transition-colors focus:outline-none focus-visible:ring-2
          focus-visible:ring-indigo-500 focus-visible:ring-offset-2 focus-visible:ring-offset-zinc-950
          ${isDragging()
            ? 'border-indigo-500 bg-indigo-950/30'
            : 'border-zinc-700 bg-zinc-900 hover:border-zinc-500 hover:bg-zinc-800/50'
          }`}
      >
        <Icon size="xl" class="text-zinc-500">
          <UploadIcon />
        </Icon>
        <div>
          <Show when={props.children} fallback={
            <p class="text-sm font-medium text-zinc-300">
              Drop files here or <span class="text-indigo-400">browse</span>
            </p>
          }>
            {props.children}
          </Show>
          <p class="mt-1 text-xs text-zinc-500">
            Max {props.maxSizeMb ?? 500} MB per file
          </p>
        </div>
      </button>
      <Show when={error()}>
        <p class="mt-2 text-xs text-red-400">{error()}</p>
      </Show>
      <input
        ref={inputRef}
        type="file"
        accept={props.accept}
        multiple={props.multiple ?? true}
        class="sr-only"
        onChange={handleChange}
      />
    </div>
  );
};
