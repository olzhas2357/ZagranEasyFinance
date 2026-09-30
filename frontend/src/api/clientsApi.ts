// src/api/clientsApi.ts

import axios, { type AxiosInstance } from 'axios';
import type { Client, CreateClientRequest, UpdateClientRequest, KanbanBoard, ClientStatus, Funnel } from '../types/client';

const configuredApiUrl = import.meta.env.VITE_API_URL?.replace(/\/$/, '');
const API_BASE_URL = !configuredApiUrl
  ? '/api'
  : configuredApiUrl.endsWith('/api')
    ? configuredApiUrl
    : `${configuredApiUrl}/api`;

type ServerClient = {
  id: number;
  name: string;
  phone?: string;
  email?: string;
  service?: string;
  contract_amount?: number;
  initial_deposit?: number;
  initial_deposit_date?: string;
  next_payment_date?: string;
  partner?: string;
  partner_commission?: number;
  responsible_manager_id?: number;
  commission_percent?: number;
  funnel: Funnel;
  stage_id: number;
  status: ClientStatus;
  created_at: string;
  updated_at: string;
};

export type ClientReceiptInfo = {
  clientId: number;
  fileName: string;
};

function toClient(client: ServerClient): Client {
  return {
    id: client.id,
    name: client.name,
    phone: client.phone,
    email: client.email,
    service: client.service,
    contractAmount: client.contract_amount,
    initialDeposit: client.initial_deposit,
    initialDepositDate: client.initial_deposit_date,
    nextPaymentDate: client.next_payment_date,
    partner: client.partner,
    partnerCommission: client.partner_commission,
    responsibleManagerId: client.responsible_manager_id,
    commissionPercent: client.commission_percent,
    funnel: client.funnel,
    stageId: client.stage_id,
    status: client.status,
    createdAt: client.created_at,
    updatedAt: client.updated_at,
  };
}

function toServerRequest(data: CreateClientRequest | UpdateClientRequest) {
  return {
    name: data.name,
    phone: data.phone,
    email: data.email,
    service: data.service,
    contract_amount: data.contractAmount,
    initial_deposit: data.initialDeposit,
    initial_deposit_date: data.initialDepositDate,
    next_payment_date: data.nextPaymentDate,
    partner: data.partner,
    partner_commission: data.partnerCommission,
    funnel: data.funnel,
    stage_id: data.stageId,
    status: data.status,
  };
}

class ClientsApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_BASE_URL}/clients`,
	  timeout: 15_000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Add token to every request
    this.client.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    });

    // Handle 401 errors
    this.client.interceptors.response.use(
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

  /**
   * Create a new client
   */
  async createClient(data: CreateClientRequest): Promise<Client> {
    const response = await this.client.post<ServerClient>('/', toServerRequest(data));
    return toClient(response.data);
  }

  /**
   * Get all clients with optional filtering
   */
  async getClients(status?: ClientStatus | 'all'): Promise<Client[]> {
    const params: Record<string, string> = {};
    if (status && status !== 'all') {
      params.status = status;
    }

    const response = await this.client.get<ServerClient[]>('/', { params });
    return (response.data || []).map(toClient);
  }

  /**
   * Get a single client by ID
   */
  async getClient(id: number): Promise<Client> {
    const response = await this.client.get<ServerClient>(`/${id}`);
    return toClient(response.data);
  }

  /**
   * Update a client
   */
  async updateClient(id: number, data: UpdateClientRequest): Promise<Client> {
    const response = await this.client.patch<ServerClient>(`/${id}`, toServerRequest(data));
    return toClient(response.data);
  }

  /**
   * Delete a client
   */
  async deleteClient(id: number): Promise<void> {
    await this.client.delete(`/${id}`);
  }

  async updateClientStage(id: number, funnel: Funnel, stageId: number): Promise<Client> {
    const response = await this.client.patch<ServerClient>(`/${id}/stage`, {
      funnel,
      stage_id: stageId,
    });
    return toClient(response.data);
  }

  async assignManager(id: number, managerId: number | null, commissionPercent?: number): Promise<Client> {
    const response = await this.client.patch<ServerClient>(`/${id}/manager`, {
      manager_id: managerId,
      commission_percent: commissionPercent,
    });
    return toClient(response.data);
  }

  async uploadReceipt(id: number, file: File): Promise<void> {
    const data = new FormData();
    data.append('file', file);
    await this.client.post(`/${id}/receipt`, data, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  }

  async getReceipts(): Promise<ClientReceiptInfo[]> {
    const response = await this.client.get<Array<{ client_id: number; file_name: string }>>('/receipts');
    return response.data.map((receipt) => ({
      clientId: receipt.client_id,
      fileName: receipt.file_name,
    }));
  }

  async downloadReceipt(id: number, fileName: string): Promise<void> {
    const response = await this.client.get<Blob>(`/${id}/receipt`, { responseType: 'blob' });
    const url = URL.createObjectURL(response.data);
    const link = document.createElement('a');
    link.href = url;
    link.download = fileName;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  }

  /**
   * Get kanban board (clients grouped by status)
   */
  async getKanbanBoard(): Promise<KanbanBoard> {
    const response = await this.client.get<{
      leads: ServerClient[];
      in_progress: ServerClient[];
      completed: ServerClient[];
    }>('/kanban/board');
    return {
      leads: response.data.leads.map(toClient),
      inProgress: response.data.in_progress.map(toClient),
      completed: response.data.completed.map(toClient),
    };
  }
}

export const clientsApi = new ClientsApiClient();
