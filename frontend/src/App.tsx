import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider, useAuth } from './context/AuthContext'
import Layout from './components/Layout'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import Transactions from './pages/Transactions'
import ClientsPage from './pages/Clients/ClientsPage'
import { EmployeesPage } from './pages/EmployeesPage'
import { ManagersPage } from './pages/ManagersPage'
import { SalariesPage } from './pages/SalariesPage'
import { TimesheetsPage } from './pages/TimesheetsPage'
import { PlansPage } from './pages/Plan/PlansPage'
import { DocumentsPage } from './pages/Plan/DocumentPage'
import { MonthClosurePage } from './pages/Plan/MonthClosurePage'
import UsersPage from './pages/UsersPage'
import { KpiPage } from './pages/KpiPage'
import { MyWorkPage } from './pages/MyWorkPage'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      staleTime: 30_000,
    },
  },
})

function ProtectedRoute({ children, resource, teamAdmin = false }: { children: React.ReactNode, resource?: string, teamAdmin?: boolean }) {
	const { isAuthenticated, isLoading, can, canManageTeam } = useAuth()
  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-slate-400">Проверяем авторизацию...</div>
      </div>
    )
  }
  if (!isAuthenticated) return <Navigate to="/login" replace />
	if ((resource && !can(resource)) || (teamAdmin && !canManageTeam)) {
		return <Layout><div className="card max-w-xl"><h1 className="text-xl font-bold mb-2">Нет доступа</h1><p className="text-slate-400">Этот раздел не входит в права вашей роли. Обратитесь к администратору компании.</p></div></Layout>
	}
  return <Layout>{children}</Layout>
}

function HomeRedirect() {
	const { permissions, isLoading } = useAuth()
	if (isLoading) return null
	if (permissions['*'] || permissions['dashboard']) return <Navigate to="/dashboard" replace />
	if (permissions['my_work']) return <Navigate to="/my" replace />
	return <Navigate to="/transactions" replace />
}

function AppRoutes() {
  const { isAuthenticated } = useAuth()
  return (
    <Routes>
    <Route path="/login" element={isAuthenticated ? <HomeRedirect /> : <Login />} />
		<Route path="/dashboard" element={<ProtectedRoute resource="dashboard"><Dashboard /></ProtectedRoute>} />
    <Route path="/clients" element={<ProtectedRoute resource="clients"><ClientsPage /></ProtectedRoute>} />
		<Route path="/transactions" element={<ProtectedRoute resource="transactions"><Transactions /></ProtectedRoute>} />
		<Route path="/employees" element={<ProtectedRoute resource="employees"><EmployeesPage /></ProtectedRoute>} />
    <Route path="/timesheets" element={<ProtectedRoute resource="timesheets"><TimesheetsPage /></ProtectedRoute>} />
		<Route path="/managers" element={<ProtectedRoute resource="managers"><ManagersPage /></ProtectedRoute>} />
		<Route path="/salaries" element={<ProtectedRoute resource="salaries"><SalariesPage /></ProtectedRoute>} />
		<Route path="/plans" element={<ProtectedRoute resource="plans"><PlansPage /></ProtectedRoute>} />
		<Route path="/documents" element={<ProtectedRoute resource="documents"><DocumentsPage /></ProtectedRoute>} /> 
		<Route path="/month-closure" element={<ProtectedRoute resource="month_closures"><MonthClosurePage /></ProtectedRoute>} /> 
		<Route path="/kpi" element={<ProtectedRoute resource="kpi"><KpiPage /></ProtectedRoute>} />
		<Route path="/my" element={<ProtectedRoute resource="my_work"><MyWorkPage /></ProtectedRoute>} />
		<Route path="/users" element={<ProtectedRoute teamAdmin><UsersPage /></ProtectedRoute>} />
		<Route path="*" element={<ProtectedRoute><HomeRedirect /></ProtectedRoute>} />
    </Routes>
  )
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AuthProvider>
          <AppRoutes />
        </AuthProvider>
      </BrowserRouter>
    </QueryClientProvider>
  )
}
