import { Component, JSX } from 'solid-js';

export interface EmptyStateProps {
  icon?: JSX.Element;
  title: string;
  description?: string;
  action?: JSX.Element;
  class?: string;
}

export const EmptyState: Component<EmptyStateProps> = (props) => (
  <div
    class={`flex flex-col items-center justify-center gap-4 rounded-xl border border-dashed
      border-zinc-800 px-6 py-16 text-center ${props.class ?? ''}`}
  >
    {props.icon && (
      <span class="text-zinc-600">{props.icon}</span>
    )}
    <div>
      <p class="text-sm font-medium text-zinc-300">{props.title}</p>
      {props.description && (
        <p class="mt-1 text-sm text-zinc-500">{props.description}</p>
      )}
    </div>
    {props.action && <div>{props.action}</div>}
  </div>
);
