import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Award, Check, Plus, RotateCcw, Trash2 } from 'lucide-react'
import { employeesApi } from '../api/employeesApi'
import type { Employee } from '../types/employee'
import {
  getErrorMessage, kpiApi,
  type KpiBonus, type KpiSummary, type KpiTask,
} from '../api/kpiApi'
import { formatMoney } from '../utils/currency'
import { useAuth } from '../context/AuthContext'
import { STATUS_LABELS, STATUS_STYLES, formatDeadline } from '../utils/taskUi'

function currentMonth(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

const input = 'w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500'
const emptyTask = { employee_id: 0, title: '', description: '', deadline: '', bonus_amount: '' }
const emptyBonus = { employee_id: 0, amount: '', reason: '' }

export function KpiPage() {
  const { user } = useAuth()
  const currency = user?.base_currency_code || 'KZT'
  const canWrite = useAuth().can('kpi', 'write')
  const [month, setMonth] = useState(currentMonth())
  const [employees, setEmployees] = useState<Employee[]>([])
  const [summary, setSummary] = useState<KpiSummary[]>([])
  const [tasks, setTasks] = useState<KpiTask[]>([])
  const [bonuses, setBonuses] = useState<KpiBonus[]>([])
  const [employeeFilter, setEmployeeFilter] = useState(0)
  const [taskForm, setTaskForm] = useState(emptyTask)
  const [bonusForm, setBonusForm] = useState(emptyBonus)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const load = useCallback(async () => {
    try {
      setError(null)
      const [s, t, b] = await Promise.all([
        kpiApi.summary(month), kpiApi.tasks(employeeFilter || undefined), kpiApi.bonuses(month),
      ])
      setSummary(s); setTasks(t); setBonuses(b)
    } catch (err) {
      setError(getErrorMessage(err, 'Не удалось загрузить KPI'))
    }
  }, [month, employeeFilter])

  useEffect(() => { load() }, [load])
  useEffect(() => {
    employeesApi.getEmployees('active').then(setEmployees).catch(() => setEmployees([]))
  }, [])

  const run = async (action: () => Promise<unknown>, fallback: string) => {
    setSaving(true)
    setError(null)
    try {
      await action()
      await load()
      return true
    } catch (err) {
      setError(getErrorMessage(err, fallback))
      return false
    } finally {
      setSaving(false)
    }
  }

  const submitTask = async (e: FormEvent) => {
    e.preventDefault()
    const ok = await run(() => kpiApi.createTask({
      employee_id: taskForm.employee_id,
      title: taskForm.title,
      description: taskForm.description,
      deadline: new Date(taskForm.deadline).toISOString(),
      bonus_amount: Number(taskForm.bonus_amount) || 0,
    }), 'Не удалось создать задачу')
    if (ok) setTaskForm(emptyTask)
  }

  const submitBonus = async (e: FormEvent) => {
    e.preventDefault()
    const ok = await run(() => kpiApi.createBonus({
      employee_id: bonusForm.employee_id, month, amount: Number(bonusForm.amount), reason: bonusForm.reason,
    }), 'Не удалось добавить бонус')
    if (ok) setBonusForm(emptyBonus)
  }

  const money = (v: number) => formatMoney(v, currency)

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between flex-wrap gap-3">
        <div>
          <h1 className="text-2xl font-bold">KPI и задачи</h1>
          <p className="text-sm text-slate-400">Бонус за задачу начисляется, если сотрудник сдал её до дедлайна и вы приняли результат.</p>
        </div>
        <input type="month" value={month} onChange={(e) => setMonth(e.target.value)} className={`${input} !w-auto`} />
      </div>

      {error && <div className="p-3 rounded-lg border border-rose-500/30 bg-rose-500/10 text-rose-200 text-sm">{error}</div>}

      <div className="card !p-0 overflow-x-auto">
        <table className="w-full text-sm">
          <thead className="text-left text-slate-400 border-b border-slate-800">
            <tr>{['Сотрудник', 'Открыто', 'Просрочено', 'В срок', 'С опозданием', 'Бонус за задачи', 'Доп. бонусы', 'Итого KPI'].map(h => <th key={h} className="px-4 py-3 font-medium">{h}</th>)}</tr>
          </thead>
          <tbody>
            {summary.map(s => (
              <tr key={s.employee_id} className="border-b border-slate-800/60">
                <td className="px-4 py-3"><div className="font-medium">{s.employee_name}</div><div className="text-xs text-slate-500">{s.position}</div></td>
                <td className="px-4 py-3">{s.open}</td>
                <td className={`px-4 py-3 ${s.overdue ? 'text-rose-300' : ''}`}>{s.overdue}</td>
                <td className="px-4 py-3 text-emerald-300">{s.done_on_time}</td>
                <td className="px-4 py-3 text-amber-300">{s.done_late}</td>
                <td className="px-4 py-3">{money(s.task_bonus)}</td>
                <td className="px-4 py-3">{money(s.manual_bonus)}</td>
                <td className="px-4 py-3 font-semibold">{money(s.total_bonus)}</td>
              </tr>
            ))}
            {summary.length === 0 && <tr><td colSpan={8} className="px-4 py-6 text-center text-slate-500">Нет активных сотрудников</td></tr>}
          </tbody>
        </table>
      </div>

      {canWrite && (
        <div className="grid lg:grid-cols-2 gap-6">
          <form onSubmit={submitTask} className="card space-y-3">
            <h2 className="font-semibold flex items-center gap-2"><Plus size={16} />Новая задача</h2>
            <select required value={taskForm.employee_id || ''} onChange={e => setTaskForm({ ...taskForm, employee_id: Number(e.target.value) })} className={input}>
              <option value="">Сотрудник</option>
              {employees.map(emp => <option key={emp.id} value={emp.id}>{emp.name}{emp.position ? ` — ${emp.position}` : ''}</option>)}
            </select>
            <input required maxLength={200} placeholder="Название задачи" value={taskForm.title} onChange={e => setTaskForm({ ...taskForm, title: e.target.value })} className={input} />
            <textarea rows={2} placeholder="Описание" value={taskForm.description} onChange={e => setTaskForm({ ...taskForm, description: e.target.value })} className={input} />
            <div className="grid grid-cols-2 gap-3">
              <input required type="datetime-local" value={taskForm.deadline} onChange={e => setTaskForm({ ...taskForm, deadline: e.target.value })} className={input} />
              <input type="number" min="0" step="0.01" placeholder={`KPI бонус, ${currency}`} value={taskForm.bonus_amount} onChange={e => setTaskForm({ ...taskForm, bonus_amount: e.target.value })} className={input} />
            </div>
            <button disabled={saving} className="px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-sm font-medium">Поставить задачу</button>
          </form>

          <form onSubmit={submitBonus} className="card space-y-3">
            <h2 className="font-semibold flex items-center gap-2"><Award size={16} />Премия за {month}</h2>
            <select required value={bonusForm.employee_id || ''} onChange={e => setBonusForm({ ...bonusForm, employee_id: Number(e.target.value) })} className={input}>
              <option value="">Сотрудник</option>
              {employees.map(emp => <option key={emp.id} value={emp.id}>{emp.name}</option>)}
            </select>
            <input required type="number" min="0.01" step="0.01" placeholder={`Сумма, ${currency}`} value={bonusForm.amount} onChange={e => setBonusForm({ ...bonusForm, amount: e.target.value })} className={input} />
            <input maxLength={300} placeholder="За что (видит сотрудник)" value={bonusForm.reason} onChange={e => setBonusForm({ ...bonusForm, reason: e.target.value })} className={input} />
            <button disabled={saving} className="px-4 py-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-sm font-medium">Выдать премию</button>
            {bonuses.length > 0 && (
              <ul className="text-sm divide-y divide-slate-800 pt-2">
                {bonuses.map(b => (
                  <li key={b.id} className="py-2 flex items-center justify-between gap-2">
                    <span>{b.employee_name} · {money(b.amount)} <span className="text-slate-500">{b.reason}</span></span>
                    <button type="button" onClick={() => run(() => kpiApi.deleteBonus(b.id), 'Не удалось удалить')} className="text-slate-500 hover:text-rose-400"><Trash2 size={15} /></button>
                  </li>
                ))}
              </ul>
            )}
          </form>
        </div>
      )}

      <div className="card !p-0 overflow-x-auto">
        <div className="px-4 py-3 flex items-center justify-between border-b border-slate-800">
          <h2 className="font-semibold">Задачи</h2>
          <select value={employeeFilter} onChange={e => setEmployeeFilter(Number(e.target.value))} className={`${input} !w-auto`}>
            <option value={0}>Все сотрудники</option>
            {employees.map(emp => <option key={emp.id} value={emp.id}>{emp.name}</option>)}
          </select>
        </div>
        <table className="w-full text-sm">
          <tbody>
            {tasks.map(t => (
              <tr key={t.id} className="border-b border-slate-800/60 align-top">
                <td className="px-4 py-3">
                  <div className="font-medium">{t.title}</div>
                  {t.description && <div className="text-xs text-slate-500 mt-0.5">{t.description}</div>}
                  <div className="text-xs text-slate-400 mt-1">{t.employee_name}</div>
                </td>
                <td className={`px-4 py-3 whitespace-nowrap ${t.overdue ? 'text-rose-300' : 'text-slate-300'}`}>
                  {formatDeadline(t.deadline)}{t.overdue && <div className="text-xs">просрочено</div>}
                </td>
                <td className="px-4 py-3 whitespace-nowrap">
                  <span className={`px-2 py-1 rounded-md text-xs ${STATUS_STYLES[t.status]}`}>{STATUS_LABELS[t.status]}</span>
                  {t.status === 'done' && <div className={`text-xs mt-1 ${t.on_time ? 'text-emerald-300' : 'text-amber-300'}`}>{t.on_time ? `Бонус ${money(t.bonus_awarded)}` : 'Сдано с опозданием — без бонуса'}</div>}
                </td>
                <td className="px-4 py-3 whitespace-nowrap text-slate-300">{money(t.bonus_amount)}</td>
                <td className="px-4 py-3 whitespace-nowrap text-right">
                  {canWrite && t.status === 'review' && <>
                    <button disabled={saving} onClick={() => run(() => kpiApi.acceptTask(t.id), 'Не удалось принять')} className="p-2 text-emerald-400 hover:bg-slate-800 rounded-lg" title="Принять"><Check size={16} /></button>
                    <button disabled={saving} onClick={() => run(() => kpiApi.returnTask(t.id), 'Не удалось вернуть')} className="p-2 text-amber-400 hover:bg-slate-800 rounded-lg" title="Вернуть в работу"><RotateCcw size={16} /></button>
                  </>}
                  {canWrite && t.status !== 'done' && (
                    <button disabled={saving} onClick={() => window.confirm('Удалить задачу?') && run(() => kpiApi.deleteTask(t.id), 'Не удалось удалить')} className="p-2 text-slate-500 hover:text-rose-400 hover:bg-slate-800 rounded-lg" title="Удалить"><Trash2 size={16} /></button>
                  )}
                </td>
              </tr>
            ))}
            {tasks.length === 0 && <tr><td className="px-4 py-6 text-center text-slate-500">Задач пока нет</td></tr>}
          </tbody>
        </table>
      </div>
    </div>
  )
}
