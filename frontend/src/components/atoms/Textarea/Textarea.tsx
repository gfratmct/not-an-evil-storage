import { Component, JSX, splitProps } from 'solid-js';

export interface TextareaProps
  extends JSX.TextareaHTMLAttributes<HTMLTextAreaElement> {
  label?: string;
  error?: string;
  hint?: string;
}

export const Textarea: Component<TextareaProps> = (props) => {
  const [local, rest] = splitProps(props, [
    'label',
    'error',
    'hint',
    'class',
    'id',
  ]);

  const id = local.id ?? `textarea-${Math.random().toString(36).slice(2)}`;

  return (
    <div class="flex flex-col gap-1">
      {local.label && (
        <label for={id} class="text-sm font-medium text-zinc-300">
          {local.label}
        </label>
      )}
      <textarea
        {...rest}
        id={id}
        class={`min-h-24 w-full resize-y rounded-lg border bg-zinc-900 px-3 py-2.5 text-sm
          text-zinc-100 placeholder:text-zinc-500 transition-colors
          border-zinc-700 hover:border-zinc-600
          focus:border-indigo-500 focus:outline-none focus:ring-1 focus:ring-indigo-500
          disabled:pointer-events-none disabled:opacity-50
          ${local.error ? 'border-red-500 focus:border-red-500 focus:ring-red-500' : ''}
          ${local.class ?? ''}`}
      />
      {local.error && <p class="text-xs text-red-400">{local.error}</p>}
      {!local.error && local.hint && (
        <p class="text-xs text-zinc-500">{local.hint}</p>
      )}
    </div>
  );
};
