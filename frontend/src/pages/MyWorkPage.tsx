import { useCallback, useEffect, useState } from 'react'
import { Award, Play, Send, Undo2 } from 'lucide-react'
import { getErrorMessage, myWorkApi, type KpiTask, type MySalary, type TaskStatus } from '../api/kpiApi'
import { formatMoney } from '../utils/currency'
import { useAuth } from '../context/AuthContext'
import { STATUS_LABELS, STATUS_STYLES, formatDeadline } from '../utils/taskUi'

function currentMonth(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

export function MyWorkPage() {
  const { user } = useAuth()
  const currency = user?.base_currency_code || 'KZT'
  const [tasks, setTasks] = useState<KpiTask[]>([])
  const [salary, setSalary] = useState<MySalary | null>(null)
  const [month, setMonth] = useState(currentMonth())
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(async () => {
    try {
      setError(null)
      const [t, s] = await Promise.all([myWorkApi.tasks(), myWorkApi.salary(month)])
      setTasks(t); setSalary(s)
    } catch (err) {
      setError(getErrorMessage(err, 'Не удалось загрузить данные'))
    }
  }, [month])

  useEffect(() => { load() }, [load])

  const setStatus = async (id: number, status: Exclude<TaskStatus, 'done'>) => {
    setBusy(true)
    try {
      await myWorkApi.setStatus(id, status)
      await load()
    } catch (err) {
      setError(getErrorMessage(err, 'Не удалось изменить статус'))
    } finally {
      setBusy(false)
    }
  }

  const money = (v: number, c: string = currency) => formatMoney(v, c)
  const kpi = salary?.kpi

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between flex-wrap gap-3">
        <div>
          <h1 className="text-2xl font-bold">Мои задачи и зарплата</h1>
          <p className="text-sm text-slate-400">Сдайте задачу до дедлайна — получите KPI бонус.</p>
        </div>
        <input type="month" value={month} onChange={(e) => setMonth(e.target.value)} className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm" />
      </div>

      {error && <div className="p-3 rounded-lg border border-rose-500/30 bg-rose-500/10 text-rose-200 text-sm">{error}</div>}

      {kpi && (
        <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <div className="card"><div className="text-xs text-slate-400">KPI бонус за месяц</div><div className="text-2xl font-bold text-emerald-300 flex items-center gap-2"><Award size={20} />{money(kpi.total_bonus)}</div></div>
          <div className="card"><div className="text-xs text-slate-400">Сдано в срок</div><div className="text-2xl font-bold">{kpi.done_on_time}</div></div>
          <div className="card"><div className="text-xs text-slate-400">С опозданием</div><div className="text-2xl font-bold text-amber-300">{kpi.done_late}</div></div>
          <div className="card"><div className="text-xs text-slate-400">Просрочено сейчас</div><div className={`text-2xl font-bold ${kpi.overdue ? 'text-rose-300' : ''}`}>{kpi.overdue}</div></div>
        </div>
      )}

      <div className="card !p-0 overflow-x-auto">
        <h2 className="px-4 py-3 font-semibold border-b border-slate-800">Задачи</h2>
        <table className="w-full text-sm">
          <tbody>
            {tasks.map(t => (
              <tr key={t.id} className="border-b border-slate-800/60 align-top">
                <td className="px-4 py-3">
                  <div className="font-medium">{t.title}</div>
                  {t.description && <div className="text-xs text-slate-500 mt-0.5">{t.description}</div>}
                </td>
                <td className={`px-4 py-3 whitespace-nowrap ${t.overdue ? 'text-rose-300' : 'text-slate-300'}`}>
                  {formatDeadline(t.deadline)}{t.overdue && <div className="text-xs">просрочено</div>}
                </td>
                <td className="px-4 py-3 whitespace-nowrap">
                  <span className={`px-2 py-1 rounded-md text-xs ${STATUS_STYLES[t.status]}`}>{STATUS_LABELS[t.status]}</span>
                </td>
                <td className="px-4 py-3 whitespace-nowrap text-emerald-300">
                  {t.status === 'done' ? (t.on_time ? `+${money(t.bonus_awarded)}` : 'без бонуса') : `бонус ${money(t.bonus_amount)}`}
                </td>
                <td className="px-4 py-3 whitespace-nowrap text-right">
                  {t.status === 'todo' && <button disabled={busy} onClick={() => setStatus(t.id, 'in_progress')} className="px-3 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-xs inline-flex items-center gap-1"><Play size={13} />В работу</button>}
                  {t.status === 'in_progress' && <button disabled={busy} onClick={() => setStatus(t.id, 'review')} className="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-xs inline-flex items-center gap-1"><Send size={13} />Сдать</button>}
                  {t.status === 'review' && <button disabled={busy} onClick={() => setStatus(t.id, 'in_progress')} className="px-3 py-1.5 rounded-lg bg-slate-700 hover:bg-slate-600 text-xs inline-flex items-center gap-1"><Undo2 size={13} />Отозвать</button>}
                </td>
              </tr>
            ))}
            {tasks.length === 0 && <tr><td className="px-4 py-6 text-center text-slate-500">Задач пока нет</td></tr>}
          </tbody>
        </table>
      </div>

      {salary && salary.bonuses.length > 0 && (
        <div className="card">
          <h2 className="font-semibold mb-2">Премии от руководителя</h2>
          <ul className="text-sm divide-y divide-slate-800">
            {salary.bonuses.map(b => <li key={b.id} className="py-2 flex justify-between"><span className="text-slate-300">{b.reason || 'Премия'}</span><span className="text-emerald-300">+{money(b.amount)}</span></li>)}
          </ul>
        </div>
      )}

      <div className="card !p-0 overflow-x-auto">
        <h2 className="px-4 py-3 font-semibold border-b border-slate-800">Моя зарплата</h2>
        <table className="w-full text-sm">
          <thead className="text-left text-slate-400 border-b border-slate-800">
            <tr>{['Месяц', 'Оклад', 'Бонусы', 'Удержания', 'Начислено', 'На руки', 'Статус'].map(h => <th key={h} className="px-4 py-3 font-medium">{h}</th>)}</tr>
          </thead>
          <tbody>
            {salary?.salaries.map(s => (
              <tr key={s.month} className="border-b border-slate-800/60">
                <td className="px-4 py-3">{s.month}</td>
                <td className="px-4 py-3">{money(s.base_salary, s.currency_code)}</td>
                <td className="px-4 py-3 text-emerald-300">{money(s.bonus, s.currency_code)}</td>
                <td className="px-4 py-3">{money(s.deductions, s.currency_code)}</td>
                <td className="px-4 py-3">{money(s.total_salary, s.currency_code)}</td>
                <td className="px-4 py-3 font-semibold">{money(s.net_salary, s.currency_code)}</td>
                <td className="px-4 py-3">{s.status === 'paid' ? 'Выплачено' : 'Утверждено'}</td>
              </tr>
            ))}
            {(!salary || salary.salaries.length === 0) && <tr><td colSpan={7} className="px-4 py-6 text-center text-slate-500">Утверждённых начислений пока нет</td></tr>}
          </tbody>
        </table>
      </div>
    </div>
  )
}
