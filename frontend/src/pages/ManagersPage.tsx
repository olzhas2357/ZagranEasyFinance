import { useEffect, useState } from 'react';
import axios from 'axios';
import { managersApi, type Manager, type ManagerNotification, type ManagerPaymentSummary, type ManagerMonthlyPlan, type ManagerDailyActivity, type ManagerKPIWeights } from '../api/managersApi';
import { useAuth } from '../context/AuthContext';
import { useNavigate } from 'react-router-dom';
import { currencySymbol, formatMoney } from '../utils/currency';

function normalizeIntegerInput(input: HTMLInputElement): number {
  const normalized = input.value.replace(/^0+(?=\d)/, '');
  if (normalized !== input.value) {
    input.value = normalized;
  }
  return Number(normalized) || 0;
}

export function ManagersPage() {
  const { user, can } = useAuth();
  const navigate = useNavigate();
  const isManager = user?.role === 'manager';
  const canAssignNewLeads = !isManager && can('managers', 'write');
  const canEditCommission = user?.role === 'owner' || user?.role === 'admin' || user?.role === 'director';
  const canEditFixedSalary = user?.role === 'owner' || user?.role === 'admin' || user?.role === 'director';
  const canEditKPIWeights = canEditCommission;
  const [managers, setManagers] = useState<Manager[]>([]);
  const [paymentSummary, setPaymentSummary] = useState<ManagerPaymentSummary[]>([]);
  const [notifications, setNotifications] = useState<ManagerNotification[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const now=new Date();
  const [planMonth,setPlanMonth]=useState(`${now.getFullYear()}-${String(now.getMonth()+1).padStart(2,'0')}`);
  const [activityDate,setActivityDate]=useState(`${now.getFullYear()}-${String(now.getMonth()+1).padStart(2,'0')}-${String(now.getDate()).padStart(2,'0')}`);
  const [plans,setPlans]=useState<ManagerMonthlyPlan[]>([]);
  const [dailyActivities,setDailyActivities]=useState<ManagerDailyActivity[]>([]);
  const [kpiWeights,setKpiWeights]=useState<ManagerKPIWeights | null>(null);
  const [savingPlanId,setSavingPlanId]=useState<number | null>(null);
  const [savingActivityId,setSavingActivityId]=useState<number | null>(null);
  const [savingWeights,setSavingWeights]=useState(false);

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
  useEffect(()=>{managersApi.getDailyActivity(activityDate).then(setDailyActivities).catch(reason=>setError(errorMessage(reason,'Не удалось загрузить дневную активность')))},[activityDate]);
  useEffect(()=>{managersApi.getKPIWeights().then(setKpiWeights).catch(reason=>setError(errorMessage(reason,'Не удалось загрузить веса KPI')))},[]);

  type EditablePlanField =
    | 'planned_revenue' | 'planned_clients' | 'planned_sales'
    | 'planned_daily_new_leads'
    | 'planned_daily_calls'
    | 'planned_daily_followups'
    | 'planned_daily_qualified_leads'
    | 'planned_daily_meetings'
    | 'planned_weekly_successful_meetings'
    | 'planned_daily_successful_meetings';
  const changePlan=(id:number,field:EditablePlanField,value:number)=>setPlans(rows=>rows.map(row=>row.manager_id===id?{
    ...row,[field]:value,
  }:row));
  const changeDailyActivity=(id:number,field:'new_leads'|'processed_leads'|'unprocessed_leads'|'calls'|'followups'|'qualified_leads'|'scheduled_meetings'|'successful_meetings',value:number)=>setDailyActivities(rows=>rows.map(row=>row.manager_id===id?{...row,[field]:value}:row));
  const saveDailyActivity=async(row:ManagerDailyActivity)=>{
    setSavingActivityId(row.manager_id);
    try {
      await managersApi.saveDailyActivity(row.manager_id,{
        date:activityDate,
        ...(canAssignNewLeads || isManager ? {new_leads:row.new_leads} : {}),
        processed_leads:row.processed_leads,
        unprocessed_leads:row.unprocessed_leads,
        calls:row.calls,
        followups:row.followups,
        qualified_leads:row.qualified_leads,
        scheduled_meetings:row.scheduled_meetings,
        successful_meetings:row.successful_meetings,
      });
      const [activity,monthlyPlans]=await Promise.all([managersApi.getDailyActivity(activityDate),managersApi.getMonthlyPlans(planMonth)]);
      setDailyActivities(activity);
      setPlans(monthlyPlans);
      setError(null);
    } catch(reason) {
      setError(errorMessage(reason,'Не удалось сохранить дневную активность'));
    } finally {
      setSavingActivityId(null);
    }
  };
  const savePlan=async(row:ManagerMonthlyPlan)=>{
    setSavingPlanId(row.manager_id);
    try {
      await managersApi.updateMonthlyPlan(row.manager_id,{
        month:planMonth,
        planned_revenue:row.planned_revenue,
        planned_clients:row.planned_clients,
        planned_daily_new_leads:row.planned_daily_new_leads,
        planned_sales:row.planned_sales,
        planned_daily_calls:row.planned_daily_calls,
        planned_daily_followups:row.planned_daily_followups,
        planned_daily_qualified_leads:row.planned_daily_qualified_leads,
        planned_daily_meetings:row.planned_daily_meetings,
        planned_weekly_successful_meetings:row.planned_weekly_successful_meetings,
        planned_daily_successful_meetings:row.planned_daily_successful_meetings,
      });
      setPlans(await managersApi.getMonthlyPlans(planMonth));
      setError(null);
    } catch(reason) {
      setError(errorMessage(reason,'Не удалось сохранить план менеджера'));
    } finally {
      setSavingPlanId(null);
    }
  };
  const saveKPIWeights=async()=>{
    if(!kpiWeights) return;
    const total=Object.values(kpiWeights).reduce((sum,weight)=>sum+weight,0);
    if(Math.abs(total-100)>0.01) {
      setError('Сумма весов KPI должна быть равна 100%');
      return;
    }
    setSavingWeights(true);
    try {
      await managersApi.updateKPIWeights(kpiWeights);
      setPlans(await managersApi.getMonthlyPlans(planMonth));
      setError(null);
    } catch(reason) {
      setError(errorMessage(reason,'Не удалось сохранить веса KPI'));
    } finally {
      setSavingWeights(false);
    }
  };
  const changeKPIWeight=(key:keyof ManagerKPIWeights,value:number)=>setKpiWeights(weights=>weights?{...weights,[key]:value}:weights);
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
          <tbody>{managers.map((manager) => <tr key={manager.id} className="border-t border-slate-800"><td className="px-6 py-4 text-slate-200">{manager.name}</td><td className="px-6 py-4 text-slate-400">{manager.email || '-'}</td><td className="px-6 py-4 text-slate-400">{manager.phone || '-'}</td><td className="px-6 py-4 text-slate-200"><div className="flex items-center gap-2"><input type="number" min="0" step="0.01" disabled={!canEditFixedSalary} value={manager.fixed_salary} onChange={e=>changeFixedSalary(manager.id,normalizeIntegerInput(e.currentTarget))} className="w-32 px-2 py-1 bg-slate-800 border border-slate-700 rounded disabled:opacity-60" /><span>{currencySymbol(user?.base_currency_code || 'KZT')}</span></div></td><td className="px-6 py-4 text-slate-200"><input type="number" min="0" max="100" step="0.01" disabled={!canEditCommission} value={manager.commission_percent_default} onChange={e=>changeCommission(manager.id,normalizeIntegerInput(e.currentTarget))} className="w-24 px-2 py-1 bg-slate-800 border border-slate-700 rounded disabled:opacity-60" /></td><td className="px-6 py-4">{(canEditFixedSalary||canEditCommission)&&<button onClick={()=>saveCompensation(manager)} className="px-3 py-1 bg-blue-600 rounded text-white">Сохранить</button>}</td></tr>)}</tbody>
        </table>}
      </div>

      <div>
        <h2 className="text-lg font-semibold text-slate-200 mb-3">Оплаты клиентов по менеджерам</h2>
        <div className="card p-0 overflow-x-auto">
          {paymentSummary.length === 0 ? <div className="p-8 text-center text-slate-500">Нет данных</div> : <table className="w-full min-w-[900px] text-sm"><thead className="bg-slate-800/60"><tr><th className="px-5 py-3 text-left text-slate-400">Менеджер</th><th className="px-5 py-3 text-right text-slate-400">Клиентов</th><th className="px-5 py-3 text-right text-slate-400">Договоры</th><th className="px-5 py-3 text-right text-slate-400">Первоначальные</th><th className="px-5 py-3 text-right text-slate-400">Транши</th><th className="px-5 py-3 text-right text-slate-400">Всего получено</th><th className="px-5 py-3 text-right text-slate-400">Остаток</th></tr></thead><tbody>{paymentSummary.map(row=><tr key={row.manager_id} className="border-t border-slate-800"><td className="px-5 py-4 text-slate-200">{row.name}</td><td className="px-5 py-4 text-right">{row.client_count}</td><td className="px-5 py-4 text-right">{formatCurrency(row.contract_amount)}</td><td className="px-5 py-4 text-right text-blue-300">{formatCurrency(row.initial_deposits)}</td><td className="px-5 py-4 text-right text-emerald-300">{formatCurrency(row.installment_payments)}</td><td className="px-5 py-4 text-right font-semibold text-emerald-300">{formatCurrency(row.total_paid)}</td><td className="px-5 py-4 text-right text-amber-300">{formatCurrency(row.remaining)}</td></tr>)}</tbody></table>}
        </div>
      </div>

      <div>
        <div className="flex items-end justify-between gap-4 mb-3">
          <div>
            <h2 className="text-lg font-semibold text-slate-200">План-контроль менеджеров</h2>
            <p className="text-xs text-slate-500">Минимальные нормативы задаёт руководитель. Звонки, встречи и оплаты показываются за выбранный день; продажи и количество сделок — за месяц.</p>
          </div>
          <div className="flex items-center gap-2">
            <label className="text-xs text-slate-400">Месяц <input type="month" value={planMonth} onChange={e=>setPlanMonth(e.target.value)} className="ml-1 px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></label>
            <label className="text-xs text-slate-400">Факт за день <input type="date" value={activityDate} onChange={e=>setActivityDate(e.target.value)} className="ml-1 px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></label>
          </div>
        </div>
        <p className="text-xs text-slate-500 mb-3">Факт за день: {new Date(`${activityDate}T00:00:00`).toLocaleDateString('ru-RU')}.</p>
        <div className="card p-0 overflow-x-auto">
          <table className="w-full min-w-[3000px] text-sm">
            <thead className="bg-slate-800/60">
              <tr>
                <th className="px-4 py-3 text-left">Менеджер</th>
                <th className="px-4 py-3">Минимальный план продаж за месяц (деньги в кассе)</th>
                <th className="px-4 py-3">Минимальный план новых лидов за день (всего, включая сайт)</th>
                <th className="px-4 py-3">Минимальный план звонков за день</th>
                <th className="px-4 py-3">Минимальный план дозвонов за день</th>
                <th className="px-4 py-3">Минимальный план квалифицированных лидов за день</th>
                <th className="px-4 py-3">Минимальный план назначенных консультаций за день</th>
                <th className="px-4 py-3">Минимальный план проведённых консультаций за день</th>
                <th className="px-4 py-3">Сделки с предоплатой за день</th>
                <th className="px-4 py-3">Сумма полученных предоплат за день</th>
                <th className="px-4 py-3">Сделки с полной оплатой за день</th>
                <th className="px-4 py-3">Сумма полученных полных оплат за день</th>
                <th className="px-4 py-3">Минимальный план количества сделок за месяц</th>
                <th className="px-4 py-3">Выполнение месячного KPI</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {plans.map(row => {
                const editable = !isManager && can('managers', 'write');
                const activity = dailyActivities.find(item => item.manager_id === row.manager_id);
                const goalInput = (field: EditablePlanField, value: number, width = 'w-20') => (
                  <input
                    disabled={!editable}
                    type="number"
                    min="0"
                    step="1"
                    value={value}
                    onChange={e => changePlan(row.manager_id, field, normalizeIntegerInput(e.currentTarget))}
                    className={`${width} px-2 py-1 bg-slate-800 rounded disabled:opacity-60`}
                  />
                );
                return (
                  <tr key={row.manager_id} className="border-t border-slate-800">
                    <td className="px-4 py-3 font-medium">{row.name}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_revenue', row.planned_revenue, 'w-28')} / <span className="text-emerald-300">{formatCurrency(row.actual_revenue)}</span></td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_daily_new_leads', row.planned_daily_new_leads)} / {activity?.new_leads ?? 0}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_daily_calls', row.planned_daily_calls)} / {activity?.calls ?? 0}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_daily_followups', row.planned_daily_followups)} / {activity?.followups ?? 0}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_daily_qualified_leads', row.planned_daily_qualified_leads)} / {activity?.qualified_leads ?? 0}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_daily_meetings', row.planned_daily_meetings)} / {activity?.scheduled_meetings ?? 0}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_daily_successful_meetings', row.planned_daily_successful_meetings)} / {activity?.successful_meetings ?? 0}</td>
                    <td className="px-4 py-3 text-center">{activity?.deals_with_prepayment ?? 0}</td>
                    <td className="px-4 py-3 text-center text-blue-300">{formatCurrency(activity?.prepayment_amount ?? 0)}</td>
                    <td className="px-4 py-3 text-center">{activity?.fully_paid_deals ?? 0}</td>
                    <td className="px-4 py-3 text-center text-emerald-300">{formatCurrency(activity?.full_payment_amount ?? 0)}</td>
                    <td className="px-4 py-3 text-center">{goalInput('planned_sales', row.planned_sales)} / {row.actual_sales}</td>
                    <td className={`px-4 py-3 text-center font-semibold ${row.completion_percent >= 100 ? 'text-emerald-300' : row.completion_percent >= 80 ? 'text-amber-300' : 'text-rose-300'}`}>{row.completion_percent.toFixed(0)}%</td>
                    <td className="px-4 py-3">{editable && <button disabled={savingPlanId === row.manager_id} onClick={() => savePlan(row)} className="px-3 py-1 bg-blue-600 rounded disabled:opacity-50">{savingPlanId === row.manager_id ? 'Сохранение...' : 'Сохранить'}</button>}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </div>

      <div>
        <div className="flex items-end justify-between gap-4 mb-3"><div><h2 className="text-lg font-semibold text-slate-200">Дневная активность менеджеров</h2><p className="text-xs text-slate-500">Факт за выбранную дату; дневные записи суммируются в месячном KPI. Новые лиды указываются общим числом за день, включая заявки с сайта.</p></div></div>
        <div className="card p-0 overflow-x-auto"><table className="w-full min-w-[1900px] text-sm">
          <thead className="bg-slate-800/60"><tr>
            <th className="px-4 py-3 text-left">Менеджер</th>
        <th className="px-4 py-3">Новые лиды за день (всего, включая сайт)</th>
        <th className="px-4 py-3">Обработанные лиды за день</th>
        <th className="px-4 py-3">Необработанные лиды за день</th>
        <th className="px-4 py-3">Звонки за день</th>
        <th className="px-4 py-3">Дозвоны за день</th>
        <th className="px-4 py-3">Квалифицированные лиды за день</th>
        <th className="px-4 py-3">Назначенные консультации за день</th>
        <th className="px-4 py-3">Проведённые консультации за день</th>
        <th className="px-4 py-3">Сделки с предоплатой за день</th>
        <th className="px-4 py-3">Сумма предоплат за день</th>
        <th className="px-4 py-3">Сделки с полной оплатой за день</th>
        <th className="px-4 py-3">Сумма полученных полных оплат за день</th>
        <th></th>
        </tr>
        </thead>
        <tbody>{dailyActivities.map(row=>{const editable=isManager||can('managers','write');const activityInput=(field:'new_leads'|'processed_leads'|'unprocessed_leads'|'calls'|'followups'|'qualified_leads'|'scheduled_meetings'|'successful_meetings',value:number)=><input disabled={field==='new_leads'?!(canAssignNewLeads||isManager):!editable} type="number" min="0" step="1" value={value} onChange={e=>changeDailyActivity(row.manager_id,field,normalizeIntegerInput(e.currentTarget))} className="w-24 px-2 py-1 bg-slate-800 rounded disabled:opacity-60" />;
        return <tr key={row.manager_id} className="border-t border-slate-800">
        <td className="px-4 py-3 font-medium">{row.name}</td>
        <td className="px-4 py-3 text-center">{activityInput('new_leads',row.new_leads)}</td>
        <td className="px-4 py-3 text-center">{activityInput('processed_leads',row.processed_leads)}</td>
        <td className="px-4 py-3 text-center">{activityInput('unprocessed_leads',row.unprocessed_leads)}</td>
        <td className="px-4 py-3 text-center">{activityInput('calls',row.calls)}</td>
        <td className="px-4 py-3 text-center">{activityInput('followups',row.followups)}</td>
        <td className="px-4 py-3 text-center">{activityInput('qualified_leads',row.qualified_leads)}</td>
        <td className="px-4 py-3 text-center">{activityInput('scheduled_meetings',row.scheduled_meetings)}</td>
        <td className="px-4 py-3 text-center">{activityInput('successful_meetings',row.successful_meetings)}</td>
        <td className="px-4 py-3 text-center">{row.deals_with_prepayment}</td>
        <td className="px-4 py-3 text-center text-blue-300">{formatCurrency(row.prepayment_amount)}</td>
        <td className="px-4 py-3 text-center">{row.fully_paid_deals}</td>
        <td className="px-4 py-3 text-center text-emerald-300">{formatCurrency(row.full_payment_amount)}</td>
        <td className="px-4 py-3">{editable&&<button disabled={savingActivityId===row.manager_id} onClick={()=>saveDailyActivity(row)} className="px-3 py-1 bg-blue-600 rounded disabled:opacity-50">{savingActivityId===row.manager_id?'Сохранение...':'Сохранить день'}</button>}</td></tr>})}</tbody></table></div>
      </div>

      {canEditKPIWeights && kpiWeights && <div className="card space-y-4">
        <div><h2 className="text-lg font-semibold text-slate-200">Веса KPI</h2><p className="text-xs text-slate-500 mt-1">Доступно владельцу, администратору и директору. Сумма весов должна быть 100%; KPI без заданного плана в процент не входят.</p></div>
        <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
          {([
            ['revenue','Продажи'],
            ['new_leads','Новые лиды'],
            ['deals','Сделки'],
            ['calls','Звонки'],
            ['followups','Дозвоны'],
            ['qualified_leads','Квалифицированные лиды'],
            ['scheduled_meetings','Назначенные встречи'],
            ['successful_meetings','Успешные встречи'],
          ] as Array<[keyof ManagerKPIWeights,string]>).map(([key,label])=><label key={key} className="text-sm text-slate-300">{label}, %<input type="number" min="0" max="100" step="0.5" value={kpiWeights[key]} onChange={e=>changeKPIWeight(key,normalizeIntegerInput(e.currentTarget))} className="mt-1 w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg" /></label>)}
        </div>
        <div className="flex items-center gap-3"><button disabled={savingWeights} onClick={saveKPIWeights} className="px-4 py-2 bg-blue-600 rounded-lg disabled:opacity-50">{savingWeights?'Сохранение...':'Сохранить веса'}</button><span className={`text-sm ${Math.abs(Object.values(kpiWeights).reduce((sum,weight)=>sum+weight,0)-100)<=0.01?'text-emerald-300':'text-amber-300'}`}>Итого: {Object.values(kpiWeights).reduce((sum,weight)=>sum+weight,0).toFixed(1)}%</span></div>
      </div>}

    </div>
  );
}
