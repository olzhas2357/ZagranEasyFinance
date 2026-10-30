// src/api/documentsApi.ts

import axios, { type AxiosInstance } from 'axios';
import type { CreateDocumentRequest, UpdateDocumentRequest, DocumentResponse, DocumentFilter } from '../types/document';

export function getDocumentError(error: unknown, fallback: string): string {
  if (!axios.isAxiosError(error)) return error instanceof Error ? error.message : fallback;
  if (!error.response) return 'Нет соединения с сервером. Проверьте доступность backend.';

  const details = typeof error.response.data === 'string' ? error.response.data.trim() : '';
  return details || `${fallback} (ошибка ${error.response.status}).`;
}

const configuredApiUrl = import.meta.env.VITE_API_URL?.replace(/\/$/, '');
const API_BASE_URL = !configuredApiUrl
  ? '/api'
  : configuredApiUrl.endsWith('/api')
    ? configuredApiUrl
    : `${configuredApiUrl}/api`;

class DocumentsApiClient {
  private api: AxiosInstance;

  constructor() {
    this.api = axios.create({
      baseURL: `${API_BASE_URL}/documents`,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Request interceptor to add token
    this.api.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    });

    // Response interceptor to handle 401
    this.api.interceptors.response.use(
      (response) => response,
      (error) => {
        if (error.response?.status === 401) {
          localStorage.removeItem('token');
          window.location.href = '/login';
        }
        return Promise.reject(error);
      }
    );
  }

  async createDocument(req: CreateDocumentRequest): Promise<DocumentResponse> {
    const response = await this.api.post<DocumentResponse>('/', req);
    return response.data;
  }

  async getDocuments(filter?: DocumentFilter): Promise<DocumentResponse[]> {
    const params = new URLSearchParams();
    if (filter) {
      if (filter.client_id) params.append('client_id', filter.client_id.toString());
      if (filter.type) params.append('type', filter.type);
      if (filter.status) params.append('status', filter.status);
      if (filter.limit) params.append('limit', filter.limit.toString());
      if (filter.offset) params.append('offset', filter.offset.toString());
    }
    const response = await this.api.get<DocumentResponse[]>('/', { params });
    return response.data;
  }

  async getDocument(id: number): Promise<DocumentResponse> {
    const response = await this.api.get<DocumentResponse>(`/${id}`);
    return response.data;
  }

  async updateDocument(id: number, req: UpdateDocumentRequest): Promise<DocumentResponse> {
    const response = await this.api.patch<DocumentResponse>(`/${id}`, req);
    return response.data;
  }

  async deleteDocument(id: number): Promise<void> {
    await this.api.delete(`/${id}`);
  }

  async getDocumentsByClient(clientId: number): Promise<DocumentResponse[]> {
    const params = new URLSearchParams({ client_id: clientId.toString() });
    const response = await this.api.get<DocumentResponse[]>('/', { params });
    return response.data;
  }

  async getDocumentsByType(type: string): Promise<DocumentResponse[]> {
    const params = new URLSearchParams({ type });
    const response = await this.api.get<DocumentResponse[]>('/', { params });
    return response.data;
  }

  /**
   * Attach or replace the scanned file (PDF/image) for a document
   */
  async attachFile(id: number, file: File): Promise<DocumentResponse> {
    const formData = new FormData();
    formData.append('file', file);
    const response = await this.api.post<DocumentResponse>(`/${id}/file`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
    return response.data;
  }

  /**
   * Download the attached file as a Blob
   */
  async downloadFile(id: number): Promise<Blob> {
    const response = await this.api.get(`/${id}/download`, { responseType: 'blob' });
    return response.data;
  }
}

export const documentsApi = new DocumentsApiClient();