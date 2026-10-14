import type { TaskStatus } from '../api/kpiApi'

export const STATUS_LABELS: Record<TaskStatus, string> = {
  todo: 'К выполнению', in_progress: 'В работе', review: 'На проверке', done: 'Принято',
}

export const STATUS_STYLES: Record<TaskStatus, string> = {
  todo: 'bg-slate-700/50 text-slate-300',
  in_progress: 'bg-blue-500/15 text-blue-300',
  review: 'bg-amber-500/15 text-amber-300',
  done: 'bg-emerald-500/15 text-emerald-300',
}

export function formatDeadline(value: string): string {
  return new Date(value).toLocaleString('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}
