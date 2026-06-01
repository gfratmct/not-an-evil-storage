import { Component, createSignal, Show, For } from 'solid-js';
import { A } from '@solidjs/router';
import { Textarea } from '~/components/atoms/Textarea';
import { Button } from '~/components/atoms/Button';
import { Spinner } from '~/components/atoms/Spinner';
import { Badge } from '~/components/atoms/Badge';
import { AlertBanner } from '~/components/molecules/AlertBanner';
import { EmptyState } from '~/components/molecules/EmptyState';
import { Icon, ChatIcon } from '~/components/atoms/Icon';
import { vectorsApi, ApiError } from '~/api';
import type { AskResponse } from '~/types';

export const AskPanel: Component = () => {
  const [question, setQuestion] = createSignal('');
  const [answer, setAnswer] = createSignal<AskResponse | null>(null);
  const [loading, setLoading] = createSignal(false);
  const [error, setError] = createSignal<string | null>(null);
  let abortController: AbortController | null = null;

  async function handleAsk() {
    const q = question().trim();
    if (!q) return;

    abortController?.abort();
    abortController = new AbortController();
    setLoading(true);
    setError(null);
    setAnswer(null);

    try {
      const result = await vectorsApi.ask({ question: q }, abortController.signal);
      setAnswer(result);
    } catch (err) {
      if (err instanceof Error && err.name === 'AbortError') return;
      setError(err instanceof ApiError ? err.message : 'Failed to get an answer.');
    } finally {
      setLoading(false);
    }
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      e.preventDefault();
      handleAsk();
    }
  }

  return (
    <div class="flex flex-col gap-4">
      <div class="flex flex-col gap-3">
        <Textarea
          label="Ask a question about your files"
          placeholder="What photos do I have with dogs? Summarise my notes on…"
          value={question()}
          onInput={(e) => setQuestion((e.currentTarget as HTMLTextAreaElement).value)}
          onKeyDown={handleKeyDown}
          rows={4}
        />
        <div class="flex items-center justify-between">
          <p class="text-xs text-zinc-500">⌘ Enter to send</p>
          <Button onClick={handleAsk} loading={loading()} disabled={!question().trim()}>
            Ask
          </Button>
        </div>
      </div>

      <Show when={error()}>
        <AlertBanner variant="error" onDismiss={() => setError(null)}>
          {error()!}
        </AlertBanner>
      </Show>

      <Show when={loading()}>
        <div class="flex items-center gap-3 rounded-xl border border-zinc-800 bg-zinc-900 px-4 py-5">
          <Spinner class="text-indigo-400" />
          <p class="text-sm text-zinc-400">Thinking… this may take a moment on local hardware.</p>
        </div>
      </Show>

      <Show when={answer()}>
        {(ans) => (
          <div class="flex flex-col gap-4">
            {/* Answer */}
            <div class="rounded-xl border border-zinc-700 bg-zinc-900 px-5 py-4">
              <p class="mb-2 text-xs font-semibold uppercase tracking-widest text-indigo-400">
                Answer
              </p>
              <p class="whitespace-pre-wrap text-sm leading-relaxed text-zinc-200">
                {ans().answer}
              </p>
            </div>

            {/* Sources */}
            <Show when={ans().sources?.length > 0}>
              <div>
                <p class="mb-2 text-xs font-semibold uppercase tracking-widest text-zinc-500">
                  Sources
                </p>
                <div class="flex flex-col gap-2">
                  <For each={ans().sources}>
                    {(src) => (
                      <A
                        href={`/files/${src.document_id}`}
                        class="flex flex-col gap-1 rounded-lg border border-zinc-800 bg-zinc-900
                          px-4 py-3 text-sm transition-colors hover:border-zinc-600"
                      >
                        <span class="font-medium text-zinc-200">{src.file_name}</span>
                        <span class="line-clamp-2 text-xs text-zinc-500">{src.content}</span>
                        <Show when={src.score !== undefined}>
                          <Badge variant="info">
                            {`score: ${src.score!.toFixed(3)}`}
                          </Badge>
                        </Show>
                      </A>
                    )}
                  </For>
                </div>
              </div>
            </Show>
          </div>
        )}
      </Show>

      <Show when={!loading() && !answer() && !error()}>
        <EmptyState
          icon={<Icon size="xl"><ChatIcon /></Icon>}
          title="Ask anything about your files"
          description="Your local AI will search and reason over your indexed documents."
        />
      </Show>
    </div>
  );
};
