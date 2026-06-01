import { Component } from 'solid-js';

export type BadgeVariant = 'default' | 'success' | 'warning' | 'danger' | 'info';

export interface BadgeProps {
  variant?: BadgeVariant;
  class?: string;
  children: string | number;
}

const VARIANT: Record<BadgeVariant, string> = {
  default: 'bg-zinc-700 text-zinc-300',
  success: 'bg-emerald-900/60 text-emerald-400',
  warning: 'bg-amber-900/60 text-amber-400',
  danger:  'bg-red-900/60 text-red-400',
  info:    'bg-indigo-900/60 text-indigo-400',
};

export const Badge: Component<BadgeProps> = (props) => (
  <span
    class={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium
      ${VARIANT[props.variant ?? 'default']} ${props.class ?? ''}`}
  >
    {props.children}
  </span>
);
