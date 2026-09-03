export const ClientStatus = {
  LEAD: 'lead',
  IN_PROGRESS: 'in_progress',
  COMPLETED: 'completed',
} as const

export type ClientStatus = typeof ClientStatus[keyof typeof ClientStatus]
 
export interface Client {
  id: number;
  name: string;
  phone?: string;
  email?: string;
  service?: string;
  contractAmount?: number;
  initialDeposit?: number;
  initialDepositDate?: string | Date;
  nextPaymentDate?: string | Date;
  partner?: string;
  partnerCommission?: number;
  status: ClientStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}
 
export interface CreateClientRequest {
  name: string;
  phone?: string;
  email?: string;
  service?: string;
  contractAmount?: number;
  initialDeposit?: number;
  initialDepositDate?: string | Date;
  nextPaymentDate?: string | Date;
  partner?: string;
  partnerCommission?: number;
  status?: ClientStatus;
}
 
export interface UpdateClientRequest {
  name?: string;
  phone?: string;
  email?: string;
  service?: string;
  contractAmount?: number;
  initialDeposit?: number;
  initialDepositDate?: string | Date;
  nextPaymentDate?: string | Date;
  partner?: string;
  partnerCommission?: number;
  status?: ClientStatus;
}
 
export interface ClientResponse {
  id: number;
  name: string;
  phone?: string;
  email?: string;
  service?: string;
  contractAmount?: number;
  initialDeposit?: number;
  initialDepositDate?: string | Date;
  nextPaymentDate?: string | Date;
  partner?: string;
  partnerCommission?: number;
  status: ClientStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}
 
export interface KanbanBoard {
  leads: ClientResponse[];
  inProgress: ClientResponse[];
  completed: ClientResponse[];
}
 
export interface ClientFilter {
  status?: ClientStatus | 'all';
  limit?: number;
  offset?: number;
}