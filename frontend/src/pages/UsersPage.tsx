import { useEffect, useState, type FormEvent } from 'react'
import { KeyRound, Plus, ShieldCheck, UserCheck, UserX, X } from 'lucide-react'
import { usersApi, type CreateUserData } from '../api/usersApi'
import type { CurrentUser } from '../api/auth'
import { useAuth } from '../context/AuthContext'

const ROLES = [
  ['admin', 'Администратор'],
  ['director', 'Директор'],
  ['operations_director', 'Операционный директор'],
  ['sales_head', 'РОП'],
  ['manager', 'Менеджер'],
  ['accountant', 'Бухгалтер'],
  ['viewer', 'Наблюдатель'],
] as const

const roleLabel = (role: string) => role === 'owner'
  ? 'Владелец компании'
  : ROLES.find(([value]) => value === role)?.[1] || role

const emptyForm: CreateUserData = { first_name: '', last_name: '', email: '', password: '', role: 'manager' }

export default function UsersPage() {
	const { user } = useAuth()
  const [users, setUsers] = useState<CurrentUser[]>([])
  const [form, setForm] = useState<CreateUserData>(emptyForm)
  const [showForm, setShowForm] = useState(false)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
	const [companyName, setCompanyName] = useState(user?.company_name || '')

  const load = async () => {
    setLoading(true)
    try { setUsers(await usersApi.list()); setError('') }
    catch { setError('Не удалось загрузить пользователей') }
    finally { setLoading(false) }
  }
  useEffect(() => { load() }, [])

  const submit = async (event: FormEvent) => {
    event.preventDefault(); setSaving(true); setError('')
    try {
      await usersApi.create(form)
      setForm(emptyForm); setShowForm(false); await load()
    } catch { setError('Не удалось создать пользователя. Проверьте email и пароль.') }
    finally { setSaving(false) }
  }

  const update = async (user: CurrentUser, patch: { role?: string; is_active?: boolean; password?: string }) => {
    try { await usersApi.update(user.id, patch); await load() }
    catch { setError('Не удалось изменить доступ пользователя') }
  }

  const resetPassword = async (user: CurrentUser) => {
    const password = window.prompt(`Новый пароль для ${user.first_name} ${user.last_name} (минимум 8 символов)`)
    if (password) await update(user, { password })
  }

	const saveCompany = async () => {
		try { await usersApi.updateCompany(companyName); window.location.reload() }
		catch { setError('Не удалось изменить название компании') }
	}

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold mb-1">Пользователи и доступ</h1>
          <p className="text-sm text-slate-400">Отдельный вход и права для каждого сотрудника компании</p>
        </div>
        <button onClick={() => setShowForm(true)} className="px-4 py-2.5 bg-blue-600 hover:bg-blue-500 rounded-lg text-sm font-semibold flex items-center gap-2">
          <Plus size={17} /> Добавить пользователя
        </button>
      </div>

      {error && <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">{error}</div>}

		<div className="card">
			<label className="block text-sm font-medium text-slate-300 mb-2">Название компании</label>
			<div className="flex gap-3 max-w-2xl"><input value={companyName} onChange={e => setCompanyName(e.target.value)} className="flex-1 px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg"/><button onClick={saveCompany} className="px-4 py-2.5 bg-slate-800 hover:bg-slate-700 border border-slate-700 rounded-lg text-sm font-semibold">Сохранить</button></div>
		</div>

      <div className="card p-0 overflow-hidden">
        {loading ? <div className="p-8 text-center text-slate-400">Загрузка...</div> : (
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-slate-800/60 border-b border-slate-800"><tr>
                <th className="px-6 py-3 text-left text-xs text-slate-400">Пользователь</th>
                <th className="px-6 py-3 text-left text-xs text-slate-400">Роль</th>
                <th className="px-6 py-3 text-left text-xs text-slate-400">Статус</th>
                <th className="px-6 py-3 text-right text-xs text-slate-400">Управление</th>
              </tr></thead>
              <tbody className="divide-y divide-slate-800/60">{users.map(user => (
                <tr key={user.id} className="hover:bg-slate-800/30">
                  <td className="px-6 py-4"><div className="font-medium">{user.first_name} {user.last_name}</div><div className="text-sm text-slate-400">{user.email}</div></td>
                  <td className="px-6 py-4">
                    {user.role === 'owner' ? <span className="text-sm text-blue-300">{roleLabel(user.role)}</span> :
                      <select value={user.role} onChange={e => update(user, { role: e.target.value })} className="bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-sm">
                        {ROLES.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                      </select>}
                  </td>
                  <td className="px-6 py-4"><span className={`inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1 rounded-full ${user.is_active ? 'bg-emerald-500/10 text-emerald-300' : 'bg-slate-700 text-slate-400'}`}>
                    {user.is_active ? <UserCheck size={14} /> : <UserX size={14} />}{user.is_active ? 'Активен' : 'Отключён'}
                  </span></td>
                  <td className="px-6 py-4 text-right space-x-2">
                    {user.role !== 'owner' && <>
                      <button title="Сменить пароль" onClick={() => resetPassword(user)} className="p-2 rounded-lg bg-slate-800 text-slate-300 hover:text-white"><KeyRound size={16} /></button>
                      <button onClick={() => update(user, { is_active: !user.is_active })} className="px-3 py-2 rounded-lg bg-slate-800 text-sm text-slate-300 hover:text-white">{user.is_active ? 'Отключить' : 'Включить'}</button>
                    </>}
                  </td>
                </tr>
              ))}</tbody>
            </table>
          </div>
        )}
      </div>

      {showForm && <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
        <form onSubmit={submit} className="card w-full max-w-lg space-y-4">
          <div className="flex justify-between items-center"><div className="flex items-center gap-2"><ShieldCheck className="text-blue-400"/><h2 className="text-lg font-bold">Новый пользователь</h2></div><button type="button" onClick={() => setShowForm(false)}><X /></button></div>
          <div className="grid grid-cols-2 gap-3">
            <input required placeholder="Имя" value={form.first_name} onChange={e => setForm({...form, first_name: e.target.value})} className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg" />
            <input required placeholder="Фамилия" value={form.last_name} onChange={e => setForm({...form, last_name: e.target.value})} className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg" />
          </div>
          <input required type="email" placeholder="Рабочий email" value={form.email} onChange={e => setForm({...form, email: e.target.value})} className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg" />
          <input required minLength={8} type="password" placeholder="Временный пароль — минимум 8 символов" value={form.password} onChange={e => setForm({...form, password: e.target.value})} className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg" />
          <select value={form.role} onChange={e => setForm({...form, role: e.target.value})} className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg">
            {ROLES.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
          <p className="text-xs text-slate-400">После создания передайте сотруднику его email и временный пароль безопасным способом.</p>
          <div className="flex justify-end gap-3"><button type="button" onClick={() => setShowForm(false)} className="px-4 py-2.5 bg-slate-800 rounded-lg">Отмена</button><button disabled={saving} className="px-4 py-2.5 bg-blue-600 rounded-lg font-semibold disabled:opacity-50">{saving ? 'Создаём...' : 'Создать доступ'}</button></div>
        </form>
      </div>}
    </div>
  )
}
