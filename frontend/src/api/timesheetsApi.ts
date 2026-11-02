import axios from 'axios';

const configuredApiUrl = import.meta.env.VITE_API_URL?.replace(/\/$/, '');
const API_BASE_URL = !configuredApiUrl
  ? '/api'
  : configuredApiUrl.endsWith('/api')
    ? configuredApiUrl
    : `${configuredApiUrl}/api`;

const api=axios.create({baseURL:`${API_BASE_URL}/timesheets`});
api.interceptors.request.use(c=>{const t=localStorage.getItem('token');if(t)c.headers.Authorization=`Bearer ${t}`;return c});

export function getTimesheetError(error: unknown, fallback = 'Не удалось загрузить табель'): string {
  if (!axios.isAxiosError(error)) return fallback;
  if (!error.response) return 'Нет соединения с сервером. Проверьте адрес API и доступность backend.';
  if (error.response.status === 403) return 'Нет доступа к табелю для вашей роли.';
  if (error.response.status === 404) return 'API табеля не найден. Перезапустите или заново разверните backend.';
  const details = typeof error.response.data === 'string' ? error.response.data.trim() : '';
  return details ? `${fallback}: ${details}` : `${fallback} (ошибка ${error.response.status}).`;
}
export type TimesheetDay={date:string;weekday:number;planned_hours:number;hours:number;kind:string;comment:string};
export type TimesheetRow={employee_id:number;name:string;days:TimesheetDay[];norm_hours:number;worked_total:number;missing_hours:number;overtime_hours:number;completion_percent:number};
export type TimesheetMonth={employee_id:number;name:string;planned_hours:number;worked_hours:number;missing_hours:number;overtime_hours:number;status:string};
export type MonthPlan={month:string;working_days:number;norm_hours:number};
export const timesheetsApi={
  async week(week:string){return (await api.get<TimesheetRow[]>('/',{params:{week}})).data||[]},
  async entry(data:{employee_id:number;date:string;hours:number;planned_hours?:number;kind:string;comment?:string}){await api.put('/entry',data)},
  async schedule(id:number,days:{weekday:number;planned_hours:number}[]){await api.put(`/employees/${id}/schedule`,{days})},
  async month(month:string){return (await api.get<TimesheetMonth[]>('/month',{params:{month}})).data||[]},
  async plan(month:string){return (await api.get<MonthPlan>('/plan',{params:{month}})).data},
  async savePlan(data:MonthPlan){await api.put('/plan',data)},
  async approve(id:number,month:string){await api.post(`/employees/${id}/approve`,{month})},
  async reopen(id:number,month:string){await api.post(`/employees/${id}/reopen`,{month})},
};
