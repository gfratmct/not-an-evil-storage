export interface FileMetadata {
  id: string;
  name: string;
  size: number;
  mime_type: string;
  created_at: string;
  indexed: boolean;
}

export interface FileListResponse {
  files: FileMetadata[];
}

export interface FileSearchResponse {
  files: FileMetadata[];
}

export type FileCategory = 'image' | 'video' | 'text' | 'document' | 'other';

export function getFileCategory(mimeType: string): FileCategory {
  if (mimeType.startsWith('image/')) return 'image';
  if (mimeType.startsWith('video/')) return 'video';
  if (mimeType.startsWith('text/')) return 'text';
  if (
    mimeType === 'application/pdf' ||
    mimeType.includes('word') ||
    mimeType.includes('spreadsheet') ||
    mimeType.includes('presentation')
  )
    return 'document';
  return 'other';
}
