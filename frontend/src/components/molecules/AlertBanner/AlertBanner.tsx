import { Component, JSX, Show } from 'solid-js';
import { Icon, AlertIcon, CheckIcon, XIcon } from '~/components/atoms/Icon';

export type AlertVariant = 'info' | 'success' | 'warning' | 'error';

export interface AlertBannerProps {
  variant?: AlertVariant;
  title?: string;
  children: JSX.Element;
  onDismiss?: () => void;
  class?: string;
}

const STYLES: Record<AlertVariant, { wrap: string; icon: string }> = {
  info:    { wrap: 'bg-indigo-900/30 border-indigo-800 text-indigo-200', icon: 'text-indigo-400' },
  success: { wrap: 'bg-emerald-900/30 border-emerald-800 text-emerald-200', icon: 'text-emerald-400' },
  warning: { wrap: 'bg-amber-900/30 border-amber-800 text-amber-200', icon: 'text-amber-400' },
  error:   { wrap: 'bg-red-900/30 border-red-800 text-red-200', icon: 'text-red-400' },
};

export const AlertBanner: Component<AlertBannerProps> = (props) => {
  const s = () => STYLES[props.variant ?? 'info'];

  return (
    <div
      role="alert"
      class={`flex items-start gap-3 rounded-xl border px-4 py-3 text-sm
        ${s().wrap} ${props.class ?? ''}`}
    >
      <Icon size="sm" class={`mt-0.5 shrink-0 ${s().icon}`}>
        <Show when={props.variant === 'success'} fallback={<AlertIcon />}>
          <CheckIcon />
        </Show>
      </Icon>
      <div class="flex-1">
        <Show when={props.title}>
          <p class="font-semibold">{props.title}</p>
        </Show>
        <div class="opacity-90">{props.children}</div>
      </div>
      <Show when={props.onDismiss}>
        <button
          onClick={props.onDismiss}
          class="shrink-0 opacity-60 hover:opacity-100 transition-opacity"
          aria-label="Dismiss"
        >
          <Icon size="sm"><XIcon /></Icon>
        </button>
      </Show>
    </div>
  );
};
