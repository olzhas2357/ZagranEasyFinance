import { type ReactNode } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import {
  LayoutDashboard,
  ArrowLeftRight,
  Users,
  UserRound,
  UserRoundCog,
  Wallet,
  CalendarRange,
  FileText,
  LockKeyhole,
  LogOut,
  Zap,
	ShieldCheck,
	Target,
	ClipboardList,
} from 'lucide-react'

const NAV = [
	{ to: '/dashboard', icon: LayoutDashboard, label: 'Обзор', resource: 'dashboard' },
	{ to: '/transactions', icon: ArrowLeftRight, label: 'Операции', resource: 'transactions' },
	{ to: '/clients', icon: Users, label: 'Клиенты', resource: 'clients' },
	{ to: '/employees', icon: UserRound, label: 'Сотрудники', resource: 'employees' },
	{ to: '/managers', icon: UserRoundCog, label: 'Менеджеры', resource: 'managers' },
  { to: '/kpi', icon: Target, label: 'KPI и задачи', resource: 'kpi' },
	{ to: '/salaries', icon: Wallet, label: 'Зарплаты', resource: 'salaries' },
	{ to: '/timesheets', icon: CalendarRange, label: 'Рабочее время', resource: 'timesheets' },
	{ to: '/my', icon: ClipboardList, label: 'Мои задачи и ЗП', resource: 'my_work', own: true },
  { to: '/plans', icon: CalendarRange, label: 'План и контроль', resource: 'plans' },
	{ to: '/documents', icon: FileText, label: 'Документы', resource: 'documents' },
	{ to: '/month-closure', icon: LockKeyhole, label: 'История закрытий', resource: 'month_closures' },
]

const ROLE_LABELS: Record<string, string> = {
	owner: 'Владелец', admin: 'Администратор', director: 'Директор',
	operations_director: 'Операционный директор', sales_head: 'РОП',
	manager: 'Менеджер', accountant: 'Бухгалтер', viewer: 'Наблюдатель',
	smm: 'SMM', targetologist: 'Таргетолог', marketer: 'Маркетолог',
	it_specialist: 'IT специалист', project_manager: 'Project manager',
}

export default function Layout({ children }: { children: ReactNode }) {
  const { pathname } = useLocation()
	const { logout, user, can, canManageTeam, permissions } = useAuth()
  const navigate = useNavigate()

  return (
    <div className="flex h-screen overflow-hidden">
      {/* Sidebar */}
      <aside className="w-60 flex-shrink-0 bg-slate-900 border-r border-slate-800 flex flex-col">
        <div className="px-6 py-5 flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-cyan-600 flex items-center justify-center">
            <Zap size={16} className="text-white" />
          </div>
          <span className="text-lg font-bold bg-gradient-to-r from-blue-400 to-cyan-400 bg-clip-text text-transparent">
            ZagranEasy Finance
          </span>
        </div>

        <nav className="flex-1 px-3 py-2 space-y-0.5">
			{NAV.filter(item => item.own ? permissions[item.resource] : can(item.resource)).map(({ to, icon: Icon, label }) => {
            const active = pathname.startsWith(to)
            return (
              <Link
                key={to}
                to={to}
                className={`flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all ${
                  active
                    ? 'bg-blue-600/20 text-blue-300 border border-blue-500/20'
                    : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800'
                }`}
              >
                <Icon size={18} />
                {label}
              </Link>
            )
          })}
			{canManageTeam && <Link to="/users" className={`flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all ${pathname.startsWith('/users') ? 'bg-blue-600/20 text-blue-300 border border-blue-500/20' : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800'}`}><ShieldCheck size={18}/>Пользователи</Link>}
        </nav>

        <div className="p-3 border-t border-slate-800">
			<div className="px-3 py-2 mb-1 min-w-0">
				<div className="text-sm font-medium text-slate-200 truncate">{user?.first_name} {user?.last_name}</div>
				<div className="text-xs text-slate-500 truncate">{user?.company_name}</div>
				<div className="text-xs text-blue-400 mt-0.5">{user ? ROLE_LABELS[user.role] || user.role : ''}</div>
			</div>
          <button
            onClick={() => { logout(); navigate('/login') }}
            className="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium text-slate-400 hover:text-red-400 hover:bg-red-500/10 transition-all"
          >
            <LogOut size={18} />
            Выйти
          </button>
        </div>
      </aside>

      {/* Main content */}
      <main className="flex-1 overflow-y-auto bg-slate-950">
        <div className="p-8">
          {children}
        </div>
      </main>
    </div>
  )
}
