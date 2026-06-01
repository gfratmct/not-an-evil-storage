import { requestJson, requestBlob, uploadMultipart } from './client';
import type { FileMetadata, FileListResponse, FileSearchResponse } from '~/types';

const BASE = '/v1/files';

export const filesApi = {
  list(): Promise<FileListResponse> {
    return requestJson<FileListResponse>(BASE);
  },

  search(q: string, signal?: AbortSignal): Promise<FileSearchResponse> {
    return requestJson<FileSearchResponse>(
      `${BASE}/search?q=${encodeURIComponent(q)}`,
      { signal },
    );
  },

  get(id: string): Promise<FileMetadata> {
    return requestJson<FileMetadata>(`${BASE}/${id}`);
  },

  upload(file: File, signal?: AbortSignal): Promise<FileMetadata> {
    return uploadMultipart<FileMetadata>(`${BASE}/upload`, file, signal);
  },

  download(id: string, signal?: AbortSignal): Promise<Blob> {
    return requestBlob(`${BASE}/${id}/download`, signal);
  },

  getBase64(id: string, signal?: AbortSignal): Promise<{ data: string; mime_type: string }> {
    return requestJson<{ data: string; mime_type: string }>(`${BASE}/${id}/base64`, { signal });
  },

  getFrame(id: string, signal?: AbortSignal): Promise<{ data: string; mime_type: string }> {
    return requestJson<{ data: string; mime_type: string }>(`${BASE}/${id}/frame`, { signal });
  },

  getContent(id: string, signal?: AbortSignal): Promise<{ content: string }> {
    return requestJson<{ content: string }>(`${BASE}/${id}/content`, { signal });
  },

  remove(id: string): Promise<void> {
    return requestJson<void>(`${BASE}/${id}`, { method: 'DELETE' });
  },

  setIndexed(id: string, indexed: boolean): Promise<FileMetadata> {
    return requestJson<FileMetadata>(`${BASE}/${id}/indexed`, {
      method: 'PATCH',
      body: JSON.stringify({ indexed }),
    });
  },
};
