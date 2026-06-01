import { Component, JSX, splitProps } from 'solid-js';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';
export type ButtonSize = 'sm' | 'md' | 'lg';

export interface ButtonProps extends JSX.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
}

const VARIANT: Record<ButtonVariant, string> = {
  primary:
    'bg-indigo-600 text-white hover:bg-indigo-500 focus-visible:ring-indigo-500',
  secondary:
    'bg-zinc-800 text-zinc-100 hover:bg-zinc-700 focus-visible:ring-zinc-500',
  danger:
    'bg-red-600 text-white hover:bg-red-500 focus-visible:ring-red-500',
  ghost:
    'bg-transparent text-zinc-400 hover:bg-zinc-800 hover:text-zinc-100 focus-visible:ring-zinc-500',
};

const SIZE: Record<ButtonSize, string> = {
  sm: 'h-7 px-3 text-xs gap-1.5',
  md: 'h-9 px-4 text-sm gap-2',
  lg: 'h-11 px-6 text-base gap-2',
};

export const Button: Component<ButtonProps> = (props) => {
  const [local, rest] = splitProps(props, [
    'variant',
    'size',
    'loading',
    'children',
    'class',
    'disabled',
  ]);

  return (
    <button
      {...rest}
      disabled={local.loading || local.disabled}
      class={`inline-flex items-center justify-center rounded-lg font-medium
        transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2
        focus-visible:ring-offset-zinc-950 disabled:pointer-events-none disabled:opacity-50
        ${VARIANT[local.variant ?? 'primary']} ${SIZE[local.size ?? 'md']} ${local.class ?? ''}`}
    >
      {local.loading && (
        <span class="size-4 animate-spin rounded-full border-2 border-current border-t-transparent" />
      )}
      {local.children}
    </button>
  );
};
