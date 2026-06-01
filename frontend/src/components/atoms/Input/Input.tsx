import { Component, JSX, splitProps } from 'solid-js';

export interface InputProps extends JSX.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  hint?: string;
  leading?: JSX.Element;
  trailing?: JSX.Element;
}

export const Input: Component<InputProps> = (props) => {
  const [local, rest] = splitProps(props, [
    'label',
    'error',
    'hint',
    'leading',
    'trailing',
    'class',
    'id',
  ]);

  const id = local.id ?? `input-${Math.random().toString(36).slice(2)}`;

  return (
    <div class="flex flex-col gap-1">
      {local.label && (
        <label for={id} class="text-sm font-medium text-zinc-300">
          {local.label}
        </label>
      )}
      <div class="relative flex items-center">
        {local.leading && (
          <span class="pointer-events-none absolute left-3 text-zinc-400">
            {local.leading}
          </span>
        )}
        <input
          {...rest}
          id={id}
          class={`h-9 w-full rounded-lg border bg-zinc-900 px-3 text-sm text-zinc-100
            placeholder:text-zinc-500 transition-colors
            border-zinc-700 hover:border-zinc-600
            focus:border-indigo-500 focus:outline-none focus:ring-1 focus:ring-indigo-500
            disabled:pointer-events-none disabled:opacity-50
            ${local.leading ? 'pl-9' : ''} ${local.trailing ? 'pr-9' : ''}
            ${local.error ? 'border-red-500 focus:border-red-500 focus:ring-red-500' : ''}
            ${local.class ?? ''}`}
        />
        {local.trailing && (
          <span class="absolute right-3 text-zinc-400">{local.trailing}</span>
        )}
      </div>
      {local.error && <p class="text-xs text-red-400">{local.error}</p>}
      {!local.error && local.hint && (
        <p class="text-xs text-zinc-500">{local.hint}</p>
      )}
    </div>
  );
};
