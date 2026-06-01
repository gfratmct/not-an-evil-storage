import { Component } from 'solid-js';

export type SpinnerSize = 'xs' | 'sm' | 'md' | 'lg';

export interface SpinnerProps {
  size?: SpinnerSize;
  class?: string;
}

const SIZE: Record<SpinnerSize, string> = {
  xs: 'size-3',
  sm: 'size-4',
  md: 'size-6',
  lg: 'size-8',
};

export const Spinner: Component<SpinnerProps> = (props) => (
  <span
    role="status"
    aria-label="Loading"
    class={`block animate-spin rounded-full border-2 border-current border-t-transparent
      ${SIZE[props.size ?? 'md']} ${props.class ?? ''}`}
  />
);
