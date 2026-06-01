export interface SearchResult {
  document_id: string;
  file_name: string;
  content: string;
  score?: number;
}

export interface SearchResponse {
  results: SearchResult[];
}

export interface AskRequest {
  question: string;
  document_id?: string;
}

export interface AskResponse {
  answer: string;
  sources: SearchResult[];
}

export interface IndexedChunk {
  id: string;
  document_id: string;
  content: string;
}

export interface DocumentChunksResponse {
  chunks: IndexedChunk[];
}
