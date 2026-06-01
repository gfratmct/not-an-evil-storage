import { Component } from 'solid-js';
import { A, useLocation } from '@solidjs/router';
import { Icon, HomeIcon, FilesIcon, SearchIcon, ChatIcon } from '~/components/atoms/Icon';

interface NavItem {
  label: string;
  href: string;
  icon: () => JSX.Element;
}

import { JSX } from 'solid-js';

const NAV_ITEMS: NavItem[] = [
  { label: 'Dashboard', href: '/', icon: HomeIcon },
  { label: 'Files', href: '/files', icon: FilesIcon },
  { label: 'Search', href: '/search', icon: SearchIcon },
  { label: 'Ask', href: '/ask', icon: ChatIcon },
];

export const Sidebar: Component = () => {
  const location = useLocation();
  const isActive = (href: string) =>
    href === '/' ? location.pathname === '/' : location.pathname.startsWith(href);

  return (
    <aside class="flex h-full w-56 flex-col border-r border-zinc-800 bg-zinc-900 px-3 py-4">
      {/* Logo */}
      <div class="mb-6 px-2">
        <span class="text-base font-semibold tracking-tight text-zinc-100">
          🔒 Not-Evil Storage
        </span>
        <p class="mt-0.5 text-xs text-zinc-500">100% local · no telemetry</p>
      </div>

      {/* Navigation */}
      <nav class="flex flex-col gap-0.5">
        {NAV_ITEMS.map((item) => (
          <A
            href={item.href}
            class={`flex items-center gap-2.5 rounded-lg px-2 py-2 text-sm font-medium transition-colors
              ${isActive(item.href)
                ? 'bg-indigo-950/60 text-indigo-300'
                : 'text-zinc-400 hover:bg-zinc-800 hover:text-zinc-100'
              }`}
          >
            <Icon size="sm">{item.icon()}</Icon>
            {item.label}
          </A>
        ))}
      </nav>

      {/* Spacer */}
      <div class="flex-1" />

      {/* Footer */}
      <p class="px-2 text-xs text-zinc-600">v0.1.0 · self-hosted</p>
    </aside>
  );
};
