// src/api/clientsApi.ts

import axios, { type AxiosInstance } from 'axios';
import type { Client, CreateClientRequest, UpdateClientRequest, KanbanBoard, ClientStatus } from '../types/client';

const API_BASE_URL = import.meta.env.VITE_API_URL || '/api';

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
  status: ClientStatus;
  created_at: string;
  updated_at: string;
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
    status: data.status,
  };
}

class ClientsApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_BASE_URL}/clients`,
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