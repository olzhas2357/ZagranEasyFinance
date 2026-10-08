import { useEffect, useState } from 'react';
import axios from 'axios';
import { managersApi, type Manager, type ManagerNotification, type ManagerPaymentSummary, type ManagerMonthlyPlan } from '../api/managersApi';
import { useAuth } from '../context/AuthContext';
import { useNavigate } from 'react-router-dom';
import { currencySymbol, formatMoney } from '../utils/currency';

export function ManagersPage() {
  const { user, can } = useAuth();
  const navigate = useNavigate();
  const isManager = user?.role === 'manager';
	const canEditCommission = user?.role === 'owner' || user?.role === 'admin' || user?.role === 'director';
	const canEditFixedSalary = user?.role === 'owner' || user?.role === 'admin' || user?.role === 'director';
  const [managers, setManagers] = useState<Manager[]>([]);
  const [paymentSummary, setPaymentSummary] = useState<ManagerPaymentSummary[]>([]);
  const [notifications, setNotifications] = useState<ManagerNotification[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const now=new Date();
  const [planMonth,setPlanMonth]=useState(`${now.getFullYear()}-${String(now.getMonth()+1).padStart(2,'0')}`);
  const [plans,setPlans]=useState<ManagerMonthlyPlan[]>([]);

  const errorMessage = (reason: unknown, fallback: string) => {
    if (axios.isAxiosError(reason)) {
      const data = reason.response?.data;
      if (typeof data === 'string' && data.trim()) return data.trim();
      if (reason.response?.status === 404) return `${fallback}: API не найден, обновите backend`;
      if (reason.response?.status === 403) return `${fallback}: аккаунт менеджера не связан с профилем (проверьте email)`;
    }
    return fallback;
  };

  const loadManagers = async () => {
    setLoading(true);
    try {
      const managersData = await managersApi.listActive();
      setManagers(managersData);
      const [paymentResult, notificationResult] = await Promise.allSettled([
        managersApi.getPaymentSummary(),
        managersApi.getNotifications(),
      ]);
      setPaymentSummary(paymentResult.status === 'fulfilled' ? paymentResult.value : []);
      setNotifications(notificationResult.status === 'fulfilled' ? notificationResult.value : []);
      const failures = [
        paymentResult.status === 'rejected' ? errorMessage(paymentResult.reason, 'Не удалось загрузить сводку оплат') : '',
        notificationResult.status === 'rejected' ? errorMessage(notificationResult.reason, 'Не удалось загрузить уведомления') : '',
      ].filter(Boolean);
      setError(failures.length ? failures.join(' · ') : null);
    } catch (reason) {
      setError(errorMessage(reason, 'Не удалось загрузить список менеджеров'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { loadManagers(); }, []);
  useEffect(()=>{managersApi.getMonthlyPlans(planMonth).then(setPlans).catch(reason=>setError(errorMessage(reason,'Не удалось загрузить планы')))},[planMonth]);

  const changePlan=(id:number,field:'planned_revenue'|'planned_clients'|'planned_sales',value:number)=>setPlans(rows=>rows.map(row=>row.manager_id===id?{...row,[field]:value}:row));
  const savePlan=async(row:ManagerMonthlyPlan)=>{await managersApi.updateMonthlyPlan(row.manager_id,{month:planMonth,planned_revenue:row.planned_revenue,planned_clients:row.planned_clients,planned_sales:row.planned_sales});setPlans(await managersApi.getMonthlyPlans(planMonth));};
  const changeCommission=(id:number,value:number)=>setManagers(rows=>rows.map(row=>row.id===id?{...row,commission_percent_default:value}:row));
  const changeFixedSalary=(id:number,value:number)=>setManagers(rows=>rows.map(row=>row.id===id?{...row,fixed_salary:value}:row));
  const saveCompensation=async(manager:Manager)=>{try{const updated=await managersApi.update(manager.id,{fixed_salary:manager.fixed_salary,commission_percent_default:manager.commission_percent_default});setManagers(rows=>rows.map(row=>row.id===updated.id?updated:row));setError(null);}catch(reason){setError(errorMessage(reason,'Не удалось сохранить оклад и процент менеджера'));}};

  const formatCurrency = (value: number) => formatMoney(value, user?.base_currency_code || 'KZT', 0);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Менеджеры</h1>
          <p className="text-sm text-slate-400 mt-1">Ответственные за клиентов и комиссии</p>
        </div>
        {!isManager && can('employees', 'write') && <button onClick={() => navigate('/employees')} className="flex items-center gap-2 px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500">
          Добавить через сотрудников
        </button>}
      </div>

      {error && <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">{error}</div>}

      {notifications.length > 0 && <div className="card">
        <div className="flex items-center justify-between mb-3"><h2 className="text-lg font-semibold">Уведомления об оплатах</h2><span className="text-xs text-slate-500">Непрочитано: {notifications.filter(item => !item.read_at).length}</span></div>
        <div className="space-y-2">{notifications.slice(0, 10).map(item => <button key={item.id} type="button" onClick={async()=>{if(!item.read_at){await managersApi.markNotificationRead(item.id);setNotifications(current=>current.map(value=>value.id===item.id?{...value,read_at:new Date().toISOString()}:value))}}} className={`w-full text-left p-3 rounded-lg border ${item.read_at?'border-slate-800 bg-slate-900/30':'border-blue-500/30 bg-blue-500/10'}`}>
          <div className="flex flex-wrap justify-between gap-2"><span className="text-sm text-slate-200"><strong>{item.manager_name}</strong>: клиент {item.client_name} {item.kind==='initial_deposit'?'внёс первоначальный взнос':'оплатил транш'}</span><span className="font-semibold text-emerald-300">+{formatCurrency(item.amount)}</span></div>
          <p className="text-xs text-slate-500 mt-1">{new Date(item.occurred_at).toLocaleDateString('ru-RU')}</p>
        </button>)}</div>
      </div>}

      <div className="card p-0 overflow-hidden">
        {loading ? <div className="p-8 text-center text-slate-500">Загрузка менеджеров...</div> : managers.length === 0 ? <div className="p-8 text-center text-slate-500">Менеджеров пока нет</div> : <table className="w-full text-sm">
          <thead className="bg-slate-800/60"><tr><th className="px-6 py-3 text-left text-slate-400">Имя</th><th className="px-6 py-3 text-left text-slate-400">Email</th><th className="px-6 py-3 text-left text-slate-400">Телефон</th><th className="px-6 py-3 text-left text-slate-400">Фикс. зарплата</th><th className="px-6 py-3 text-left text-slate-400">Комиссия, %</th><th className="px-6 py-3"></th></tr></thead>
          <tbody>{managers.map((manager) => <tr key={manager.id} className="border-t border-slate-800"><td className="px-6 py-4 text-slate-200">{manager.name}</td><td className="px-6 py-4 text-slate-400">{manager.email || '-'}</td><td className="px-6 py-4 text-slate-400">{manager.phone || '-'}</td><td className="px-6 py-4 text-slate-200"><div className="flex items-center gap-2"><input type="number" min="0" step="0.01" disabled={!canEditFixedSalary} value={manager.fixed_salary} onChange={e=>changeFixedSalary(manager.id,Number(e.target.value))} className="w-32 px-2 py-1 bg-slate-800 border border-slate-700 rounded disabled:opacity-60" /><span>{currencySymbol(user?.base_currency_code || 'KZT')}</span></div></td><td className="px-6 py-4 text-slate-200"><input type="number" min="0" max="100" step="0.01" disabled={!canEditCommission} value={manager.commission_percent_default} onChange={e=>changeCommission(manager.id,Number(e.target.value))} className="w-24 px-2 py-1 bg-slate-800 border border-slate-700 rounded disabled:opacity-60" /></td><td className="px-6 py-4">{(canEditFixedSalary||canEditCommission)&&<button onClick={()=>saveCompensation(manager)} className="px-3 py-1 bg-blue-600 rounded text-white">Сохранить</button>}</td></tr>)}</tbody>
        </table>}
      </div>

      <div>
        <h2 className="text-lg font-semibold text-slate-200 mb-3">Оплаты клиентов по менеджерам</h2>
        <div className="card p-0 overflow-x-auto">
          {paymentSummary.length === 0 ? <div className="p-8 text-center text-slate-500">Нет данных</div> : <table className="w-full min-w-[900px] text-sm"><thead className="bg-slate-800/60"><tr><th className="px-5 py-3 text-left text-slate-400">Менеджер</th><th className="px-5 py-3 text-right text-slate-400">Клиентов</th><th className="px-5 py-3 text-right text-slate-400">Договоры</th><th className="px-5 py-3 text-right text-slate-400">Первоначальные</th><th className="px-5 py-3 text-right text-slate-400">Транши</th><th className="px-5 py-3 text-right text-slate-400">Всего получено</th><th className="px-5 py-3 text-right text-slate-400">Остаток</th></tr></thead><tbody>{paymentSummary.map(row=><tr key={row.manager_id} className="border-t border-slate-800"><td className="px-5 py-4 text-slate-200">{row.name}</td><td className="px-5 py-4 text-right">{row.client_count}</td><td className="px-5 py-4 text-right">{formatCurrency(row.contract_amount)}</td><td className="px-5 py-4 text-right text-blue-300">{formatCurrency(row.initial_deposits)}</td><td className="px-5 py-4 text-right text-emerald-300">{formatCurrency(row.installment_payments)}</td><td className="px-5 py-4 text-right font-semibold text-emerald-300">{formatCurrency(row.total_paid)}</td><td className="px-5 py-4 text-right text-amber-300">{formatCurrency(row.remaining)}</td></tr>)}</tbody></table>}
        </div>
      </div>

      <div>
        <div className="flex items-end justify-between gap-4 mb-3"><div><h2 className="text-lg font-semibold text-slate-200">План-контроль менеджеров</h2><p className="text-xs text-slate-500">Факт рассчитывается автоматически за выбранный месяц</p></div><input type="month" value={planMonth} onChange={e=>setPlanMonth(e.target.value)} className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></div>
        <div className="card p-0 overflow-x-auto"><table className="w-full min-w-[1000px] text-sm"><thead className="bg-slate-800/60"><tr><th className="px-4 py-3 text-left">Менеджер</th><th className="px-4 py-3">Оплаты: план / факт</th><th className="px-4 py-3">Новые клиенты: план / факт</th><th className="px-4 py-3">Сделки: план / факт</th><th className="px-4 py-3">Выполнение</th><th></th></tr></thead><tbody>{plans.map(row=>{const percent=row.planned_revenue>0?row.actual_revenue/row.planned_revenue*100:0;return <tr key={row.manager_id} className="border-t border-slate-800"><td className="px-4 py-3 font-medium">{row.name}</td><td className="px-4 py-3 text-center"><input disabled={isManager||!can('managers','write')} type="number" min="0" value={row.planned_revenue} onChange={e=>changePlan(row.manager_id,'planned_revenue',Number(e.target.value))} className="w-28 px-2 py-1 bg-slate-800 rounded disabled:opacity-60" /> / <span className="text-emerald-300">{formatCurrency(row.actual_revenue)}</span></td><td className="px-4 py-3 text-center"><input disabled={isManager||!can('managers','write')} type="number" min="0" value={row.planned_clients} onChange={e=>changePlan(row.manager_id,'planned_clients',Number(e.target.value))} className="w-16 px-2 py-1 bg-slate-800 rounded disabled:opacity-60" /> / {row.actual_clients}</td><td className="px-4 py-3 text-center"><input disabled={isManager||!can('managers','write')} type="number" min="0" value={row.planned_sales} onChange={e=>changePlan(row.manager_id,'planned_sales',Number(e.target.value))} className="w-16 px-2 py-1 bg-slate-800 rounded disabled:opacity-60" /> / {row.actual_sales}</td><td className={`px-4 py-3 text-center font-semibold ${percent>=100?'text-emerald-300':percent>=80?'text-amber-300':'text-rose-300'}`}>{percent.toFixed(0)}%</td><td className="px-4 py-3">{!isManager&&can('managers','write')&&<button onClick={()=>savePlan(row)} className="px-3 py-1 bg-blue-600 rounded">Сохранить</button>}</td></tr>})}</tbody></table></div>
      </div>

    </div>
  );
}
