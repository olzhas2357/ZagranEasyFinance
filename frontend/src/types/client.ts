export const ClientStatus = {
  LEAD: 'lead',
  IN_PROGRESS: 'in_progress',
  COMPLETED: 'completed',
} as const

export type ClientStatus = typeof ClientStatus[keyof typeof ClientStatus]

export const Funnel = {
  SALES: 'sales',
  SUPPORT: 'support',
} as const

export type Funnel = typeof Funnel[keyof typeof Funnel]
 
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
  responsibleManagerId?: number;
  commissionPercent?: number;
  funnel: Funnel;
  stageId: number;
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
  responsibleManagerId?: number;
  commissionPercent?: number;
  funnel?: Funnel;
  stageId?: number;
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
  responsibleManagerId?: number;
  commissionPercent?: number;
  funnel?: Funnel;
  stageId?: number;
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
  funnel: Funnel;
  stageId: number;
  status: ClientStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}
 
export interface KanbanBoard {
  leads: ClientResponse[];
  inProgress: ClientResponse[];
  completed: ClientResponse[];
}

export interface FunnelStage {
  id: number;
  name: string;
}
 
export interface ClientFilter {
  status?: ClientStatus | 'all';
  limit?: number;
  offset?: number;
}