import { Component, JSX } from 'solid-js';

export interface HeaderProps {
  title: string;
  description?: string;
  actions?: JSX.Element;
}

export const Header: Component<HeaderProps> = (props) => (
  <div class="flex flex-wrap items-start justify-between gap-4 border-b border-zinc-800 px-6 py-5">
    <div>
      <h1 class="text-xl font-semibold text-zinc-100">{props.title}</h1>
      {props.description && (
        <p class="mt-0.5 text-sm text-zinc-400">{props.description}</p>
      )}
    </div>
    {props.actions && <div class="flex items-center gap-2">{props.actions}</div>}
  </div>
);
