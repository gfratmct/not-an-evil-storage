import { requestJson } from './client';
import type {
  SearchResponse,
  AskRequest,
  AskResponse,
  DocumentChunksResponse,
} from '~/types';

const BASE = '/v1/vectors';

export const vectorsApi = {
  search(
    q: string,
    limit = 10,
    signal?: AbortSignal,
  ): Promise<SearchResponse> {
    return requestJson<SearchResponse>(
      `${BASE}/search?q=${encodeURIComponent(q)}&limit=${limit}`,
      { signal },
    );
  },

  ask(payload: AskRequest, signal?: AbortSignal): Promise<AskResponse> {
    return requestJson<AskResponse>(`${BASE}/ask`, {
      method: 'POST',
      body: JSON.stringify(payload),
      signal,
    });
  },

  getDocumentChunks(documentId: string): Promise<DocumentChunksResponse> {
    return requestJson<DocumentChunksResponse>(
      `${BASE}/document/${documentId}`,
    );
  },

  deleteDocument(documentId: string): Promise<void> {
    return requestJson<void>(`${BASE}/document/${documentId}`, {
      method: 'DELETE',
    });
  },
};
