import { Component, JSX } from 'solid-js';
import { Sidebar } from '~/components/organisms/Sidebar';

export interface MainLayoutProps {
  children: JSX.Element;
}

/**
 * MainLayout — the root page shell.
 * Renders the Sidebar on the left and a scrollable main content area on the right.
 */
export const MainLayout: Component<MainLayoutProps> = (props) => (
  <div class="flex h-screen overflow-hidden bg-zinc-950">
    <Sidebar />
    <main class="flex flex-1 flex-col overflow-y-auto">
      {props.children}
    </main>
  </div>
);
