// src/types/document.ts

export const DocumentType = {
  CONTRACT: 'contract',
  ACCOUNT: 'account',
  ACT: 'act',
  INVOICE: 'invoice',
} as const

export type DocumentType = typeof DocumentType[keyof typeof DocumentType]

export interface Document {
  id: number;
  client_id: number;
  type: DocumentType;
  number: string;
  amount: number;
  date: string;
  description?: string;
  status: string;
  created_at: string;
  updated_at: string;
  file_name?: string;
  file_size?: number;
  mime_type?: string;
  download_url?: string;
}

export interface CreateDocumentRequest {
  client_id: number;
  type: DocumentType;
  number: string;
  amount: number;
  date: string;
  description?: string;
}

export interface UpdateDocumentRequest {
  type?: DocumentType;
  number?: string;
  amount?: number;
  date?: string;
  description?: string;
  status?: string;
}

export interface DocumentResponse {
  id: number;
  client_id: number;
  type: DocumentType;
  number: string;
  amount: number;
  date: string;
  description?: string;
  status: string;
  created_at: string;
  updated_at: string;
  file_name?: string;
  file_size?: number;
  mime_type?: string;
  download_url?: string;
}

export interface DocumentFilter {
  client_id?: number;
  type?: DocumentType;
  status?: string;
  limit?: number;
  offset?: number;
}