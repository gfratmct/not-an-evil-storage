import { Component } from 'solid-js';
import { Header } from '~/components/organisms/Header';
import { AskPanel } from '~/components/organisms/AskPanel';

export const Ask: Component = () => (
  <>
    <Header
      title="Ask"
      description="Ask questions answered from your own files using local AI (RAG)."
    />
    <div class="p-6">
      <AskPanel />
    </div>
  </>
);
