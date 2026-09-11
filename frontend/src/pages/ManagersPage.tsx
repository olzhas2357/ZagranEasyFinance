import { useEffect, useState } from 'react';
import { Plus } from 'lucide-react';
import { managersApi, type Manager, type ManagerSalaryReport } from '../api/managersApi';

export function ManagersPage() {
  const [managers, setManagers] = useState<Manager[]>([]);
  const [salaryReport, setSalaryReport] = useState<ManagerSalaryReport[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [fixedSalary, setFixedSalary] = useState('');
  const [commission, setCommission] = useState('');

  const loadManagers = async () => {
    setLoading(true);
    try {
      const [managersData, reportData] = await Promise.all([
        managersApi.listActive(),
        managersApi.getSalaryReport(),
      ]);
      setManagers(managersData);
      setSalaryReport(reportData);
      setError(null);
    } catch {
      setError('Не удалось загрузить менеджеров. Проверьте, применена ли миграция managers.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { loadManagers(); }, []);

  const createManager = async (event: React.FormEvent) => {
    event.preventDefault();
    try {
      await managersApi.create({
        name,
        email: email || undefined,
        phone: phone || undefined,
        fixed_salary: Number(fixedSalary) || 0,
        commission_percent_default: Number(commission) || 0,
      });
      setName(''); setEmail(''); setPhone(''); setFixedSalary(''); setCommission(''); setShowForm(false);
      await loadManagers();
    } catch {
      setError('Не удалось создать менеджера');
    }
  };

  const formatCurrency = (value: number) => value.toLocaleString('ru-RU');

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Менеджеры</h1>
          <p className="text-sm text-slate-400 mt-1">Ответственные за клиентов и комиссии</p>
        </div>
        <button onClick={() => setShowForm((value) => !value)} className="flex items-center gap-2 px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500">
          <Plus size={16} /> Добавить менеджера
        </button>
      </div>

      {error && <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">{error}</div>}

      {showForm && <form onSubmit={createManager} className="card grid grid-cols-1 md:grid-cols-5 gap-4">
        <input required value={name} onChange={(event) => setName(event.target.value)} placeholder="Имя менеджера" className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm" />
        <input type="email" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="Email" className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm" />
        <input value={phone} onChange={(event) => setPhone(event.target.value)} placeholder="Телефон" className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm" />
        <input type="number" min="0" step="0.01" value={fixedSalary} onChange={(event) => setFixedSalary(event.target.value)} placeholder="Фикс. зарплата (₸)" className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm" />
        <div className="flex gap-2">
          <input required type="number" min="0" max="100" step="0.01" value={commission} onChange={(event) => setCommission(event.target.value)} placeholder="Комиссия %" className="min-w-0 flex-1 px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm" />
          <button type="submit" className="px-4 py-2 bg-emerald-600 text-white rounded-lg text-sm font-semibold">Сохранить</button>
        </div>
      </form>}

      <div className="card p-0 overflow-hidden">
        {loading ? <div className="p-8 text-center text-slate-500">Загрузка менеджеров...</div> : managers.length === 0 ? <div className="p-8 text-center text-slate-500">Менеджеров пока нет</div> : <table className="w-full text-sm">
          <thead className="bg-slate-800/60"><tr><th className="px-6 py-3 text-left text-slate-400">Имя</th><th className="px-6 py-3 text-left text-slate-400">Email</th><th className="px-6 py-3 text-left text-slate-400">Телефон</th><th className="px-6 py-3 text-left text-slate-400">Фикс. зарплата</th><th className="px-6 py-3 text-left text-slate-400">Дефолтная комиссия</th></tr></thead>
          <tbody>{managers.map((manager) => <tr key={manager.id} className="border-t border-slate-800"><td className="px-6 py-4 text-slate-200">{manager.name}</td><td className="px-6 py-4 text-slate-400">{manager.email || '-'}</td><td className="px-6 py-4 text-slate-400">{manager.phone || '-'}</td><td className="px-6 py-4 text-slate-200">{formatCurrency(manager.fixed_salary)} ₸</td><td className="px-6 py-4 text-slate-200">{manager.commission_percent_default}%</td></tr>)}</tbody>
        </table>}
      </div>

      <div>
        <h2 className="text-lg font-semibold text-slate-200 mb-3">Расчёт зарплаты менеджеров</h2>
        <div className="card p-0 overflow-hidden">
          {loading ? <div className="p-8 text-center text-slate-500">Загрузка...</div> : salaryReport.length === 0 ? <div className="p-8 text-center text-slate-500">Нет данных</div> : <table className="w-full text-sm">
            <thead className="bg-slate-800/60">
              <tr>
                <th className="px-6 py-3 text-left text-slate-400">Менеджер</th>
                <th className="px-6 py-3 text-left text-slate-400">Фикс. зарплата</th>
                <th className="px-6 py-3 text-left text-slate-400">Клиентов</th>
                <th className="px-6 py-3 text-left text-slate-400">Оплачено клиентами</th>
                <th className="px-6 py-3 text-left text-slate-400">% с продаж</th>
                <th className="px-6 py-3 text-left text-slate-400">Итоговая зарплата</th>
              </tr>
            </thead>
            <tbody>{salaryReport.map((row) => <tr key={row.manager_id} className="border-t border-slate-800">
              <td className="px-6 py-4 text-slate-200">{row.name}</td>
              <td className="px-6 py-4 text-slate-400">{formatCurrency(row.fixed_salary)} ₸</td>
              <td className="px-6 py-4 text-slate-400">{row.client_count}</td>
              <td className="px-6 py-4 text-slate-400">{formatCurrency(row.total_paid)} ₸</td>
              <td className="px-6 py-4 text-slate-400">{row.commission_percent}%</td>
              <td className="px-6 py-4 font-semibold text-emerald-300">{formatCurrency(row.total_salary)} ₸</td>
            </tr>)}</tbody>
          </table>}
        </div>
      </div>
    </div>
  );
}