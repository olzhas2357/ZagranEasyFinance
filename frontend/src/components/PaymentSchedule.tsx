import { useEffect, useState, type FormEvent } from 'react'
import axios from 'axios'
import { paymentsApi, type ClientPayment, type Installment } from '../api/paymentsApi'
import type { Client } from '../types/client'
import { useAuth } from '../context/AuthContext'
import { formatMoney } from '../utils/currency'

const today = () => {
  const date = new Date()
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}
const statusText: Record<Installment['status'], string> = {
  planned: 'Ожидается', partial: 'Частично', paid: 'Оплачено', overdue: 'Просрочено', cancelled: 'Отменено',
}

const apiError = (error: unknown, fallback: string) => {
  if (axios.isAxiosError(error)) {
    const data = error.response?.data
    if (typeof data === 'string' && data.trim()) return data.trim()
    if (data && typeof data === 'object' && 'error' in data && typeof data.error === 'string') return data.error
    if (error.response?.status === 404) return 'API графика оплат не найден. Перезапустите или обновите backend.'
  }
  return fallback
}

export function PaymentSchedule({ client, onBack }: { client: Client; onBack: () => void }) {
  const { user } = useAuth()
  const money = (value: number) => formatMoney(value, user?.base_currency_code || 'KZT')
  const [items, setItems] = useState<Installment[]>([])
  const [history, setHistory] = useState<ClientPayment[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [form, setForm] = useState({ amount: '', due_date: '', notes: '' })
  const [paying, setPaying] = useState<Installment | null>(null)
  const [payment, setPayment] = useState({ amount: '', paid_at: today(), file: null as File | null })

  const load = async () => {
    setLoading(true)
    try {
      const [schedule, payments] = await Promise.all([paymentsApi.list(client.id), paymentsApi.history(client.id)])
      setItems(schedule); setHistory(payments); setError(null)
    }
    catch (error) { setError(apiError(error, 'Не удалось загрузить график оплат')) }
    finally { setLoading(false) }
  }
  useEffect(() => { load() }, [client.id])

  const add = async (event: FormEvent) => {
    event.preventDefault()
    try {
      await paymentsApi.create(client.id, { amount: Number(form.amount), due_date: form.due_date, notes: form.notes })
      setForm({ amount: '', due_date: '', notes: '' }); await load()
    } catch (error) { setError(apiError(error, 'Не удалось добавить транш')) }
  }

  const acceptPayment = async (event: FormEvent) => {
    event.preventDefault()
    if (!paying || !payment.file) return
    try {
      await paymentsApi.pay(paying.id, Number(payment.amount), payment.paid_at, payment.file)
      setPaying(null); setPayment({ amount: '', paid_at: today(), file: null }); await load()
    } catch (error) { setError(apiError(error, 'Не удалось принять оплату. Проверьте сумму и чек.')) }
  }

  return <div className="space-y-6">
    <button onClick={onBack} className="text-sm text-blue-400 hover:text-blue-300">← Назад к клиентам</button>
    <div><h1 className="text-2xl font-bold">График оплат — {client.name}</h1><p className="text-sm text-slate-400 mt-1">Договор: {money(client.contractAmount || 0)}</p></div>
    {error && <div className="p-3 rounded-lg border border-rose-500/20 bg-rose-500/10 text-rose-300">{error}</div>}

    <form onSubmit={add} className="card grid grid-cols-1 md:grid-cols-4 gap-3 items-end">
      <div><label className="block text-xs text-slate-400 mb-1">Сумма транша</label><input type="number" min="0.01" step="0.01" required value={form.amount} onChange={e=>setForm({...form,amount:e.target.value})} className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></div>
      <div><label className="block text-xs text-slate-400 mb-1">Дата оплаты</label><input type="date" required value={form.due_date} onChange={e=>setForm({...form,due_date:e.target.value})} className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></div>
      <div><label className="block text-xs text-slate-400 mb-1">Комментарий</label><input value={form.notes} onChange={e=>setForm({...form,notes:e.target.value})} placeholder="Например, второй транш" className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></div>
      <button className="px-4 py-2 bg-blue-600 hover:bg-blue-500 rounded-lg font-medium">Добавить транш</button>
    </form>

    <div className="card p-0 overflow-x-auto">
      {loading ? <div className="p-8 text-center text-slate-500">Загрузка...</div> : items.length === 0 ? <div className="p-8 text-center text-slate-500">График оплат пока пуст</div> : <table className="w-full min-w-[760px] text-sm"><thead><tr className="border-b border-slate-800 text-slate-400"><th className="p-4 text-left">Дата</th><th className="p-4 text-right">Сумма</th><th className="p-4 text-right">Оплачено</th><th className="p-4 text-left">Статус</th><th className="p-4 text-left">Комментарий</th><th className="p-4 text-right">Действия</th></tr></thead><tbody>{items.map(item=><tr key={item.id} className="border-b border-slate-800/60"><td className="p-4">{new Date(item.due_date).toLocaleDateString('ru-RU')}</td><td className="p-4 text-right">{money(item.amount)}</td><td className="p-4 text-right text-emerald-400">{money(item.paid_amount)}</td><td className={`p-4 ${item.status==='overdue'?'text-rose-400':item.status==='paid'?'text-emerald-400':'text-amber-300'}`}>{statusText[item.status]}</td><td className="p-4 text-slate-400">{item.notes || '—'}</td><td className="p-4 text-right space-x-3">{item.status!=='paid'&&item.status!=='cancelled'&&<button onClick={()=>{setPaying(item);setPayment({amount:String(item.amount-item.paid_amount),paid_at:today(),file:null})}} className="text-emerald-400 hover:text-emerald-300">Принять оплату</button>}{item.paid_amount===0&&<button onClick={async()=>{await paymentsApi.delete(item.id);load()}} className="text-rose-400 hover:text-rose-300">Удалить</button>}</td></tr>)}</tbody></table>}
    </div>

    {history.length > 0 && <div className="card">
      <h2 className="font-semibold mb-3">История полученных оплат</h2>
      <div className="space-y-2">{history.map(item => <div key={item.id} className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-800 py-2 last:border-0">
        <span className="text-sm text-slate-400">{new Date(item.paid_at).toLocaleDateString('ru-RU')}</span>
        <span className="text-sm font-medium text-emerald-400">+{money(item.amount)}</span>
        <button type="button" onClick={()=>paymentsApi.downloadReceipt(item.id,item.receipt_file_name)} className="text-sm text-blue-400 hover:text-blue-300">Скачать чек</button>
      </div>)}</div>
    </div>}

    {paying && <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4"><form onSubmit={acceptPayment} className="card w-full max-w-md space-y-4"><h2 className="text-lg font-semibold">Принять оплату</h2><p className="text-sm text-slate-400">Остаток: {money(paying.amount-paying.paid_amount)}</p><div><label className="block text-xs text-slate-400 mb-1">Полученная сумма</label><input type="number" min="0.01" max={paying.amount-paying.paid_amount} step="0.01" required value={payment.amount} onChange={e=>setPayment({...payment,amount:e.target.value})} className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></div><div><label className="block text-xs text-slate-400 mb-1">Дата оплаты</label><input type="date" required value={payment.paid_at} onChange={e=>setPayment({...payment,paid_at:e.target.value})} className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></div><div><label className="block text-xs text-slate-400 mb-1">Чек *</label><input type="file" required accept="application/pdf,image/jpeg,image/png,image/webp" onChange={e=>setPayment({...payment,file:e.target.files?.[0]||null})} className="w-full text-sm text-slate-400" /></div><div className="flex gap-3"><button type="button" onClick={()=>setPaying(null)} className="flex-1 py-2 bg-slate-800 rounded-lg">Отмена</button><button className="flex-1 py-2 bg-emerald-600 hover:bg-emerald-500 rounded-lg font-medium">Подтвердить</button></div></form></div>}
  </div>
}
