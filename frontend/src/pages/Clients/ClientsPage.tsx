// src/pages/Clients/ClientsPage.tsx

import { useEffect, useState } from 'react';
import { ClientStatus, Funnel, type Client, type KanbanBoard, type FunnelStage } from '../../types/client';
import { clientsApi } from '../../api/clientsApi';
import { ClientForm } from '../../components/ClientForm';
import { PaymentSchedule } from '../../components/PaymentSchedule';
import { paymentsApi, type Installment } from '../../api/paymentsApi';
import { useAuth } from '../../context/AuthContext';
import { currencySymbol, formatMoney } from '../../utils/currency';

type ViewMode = 'table' | 'kanban';

export default function ClientsPage() {
  const { user } = useAuth();
  const baseCurrency = user?.base_currency_code || 'KZT';
  const [clients, setClients] = useState<Client[]>([]);
  const [kanbanBoard, setKanbanBoard] = useState<KanbanBoard | null>(null);
  const [viewMode, setViewMode] = useState<ViewMode>('table');
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [selectedClient, setSelectedClient] = useState<Client | null>(null);
  const [newClientFunnel, setNewClientFunnel] = useState<Funnel>(Funnel.SALES);
  const [newClientStageId, setNewClientStageId] = useState(1);
  const [statusFilter, setStatusFilter] = useState<ClientStatus | 'all'>('all');
  const [receipts, setReceipts] = useState<Record<number, string>>({});
  const [paymentClient, setPaymentClient] = useState<Client | null>(null);
  const [upcomingPayments, setUpcomingPayments] = useState<Installment[]>([]);

  useEffect(() => {
    loadData();
  }, [statusFilter, viewMode]);

  const loadData = async () => {
    setLoading(true);
    try {
      const receiptList = await clientsApi.getReceipts().catch(() => []);
      setReceipts(Object.fromEntries(receiptList.map((receipt) => [receipt.clientId, receipt.fileName])));
      setUpcomingPayments(await paymentsApi.upcoming(3).catch(() => []));
      if (viewMode === 'kanban') {
        const data = await clientsApi.getClients();
        setKanbanBoard({
          leads: data,
          inProgress: [],
          completed: [],
        });
      } else {
        const status = statusFilter !== 'all' ? (statusFilter as ClientStatus) : undefined;
        const data = await clientsApi.getClients(status);
        setClients(Array.isArray(data) ? data : []);
      }
    } catch (error) {
      console.error('Failed to load clients:', error);
    } finally {
      setLoading(false);
    }
  };

  const downloadReceipt = async (clientId: number) => {
    const fileName = receipts[clientId];
    if (!fileName) return;
    try {
      await clientsApi.downloadReceipt(clientId, fileName);
    } catch (error) {
      console.error('Failed to download receipt:', error);
    }
  };

  const handleDeleteClient = async (id: number) => {
    if (confirm('Вы уверены, что хотите удалить этого клиента?')) {
      try {
        await clientsApi.deleteClient(id);
        setClients(clients.filter((c) => c.id !== id));
      } catch (error) {
        console.error('Failed to delete client:', error);
      }
    }
  };

  if (paymentClient) {
    return <PaymentSchedule client={paymentClient} onBack={() => { setPaymentClient(null); loadData(); }} />;
  }

  if (showForm) {
    return (
      <div className="space-y-6">
        <button
          onClick={() => {
            setShowForm(false);
            setSelectedClient(null);
            loadData();
          }}
          className="text-sm text-blue-400 hover:text-blue-300 transition-colors"
        >
          ← Назад к списку
        </button>
        <ClientForm
          client={selectedClient || undefined}
          onSuccess={() => {
            setShowForm(false);
            setSelectedClient(null);
            loadData();
          }}
          onCancel={() => {
            setShowForm(false);
            setSelectedClient(null);
          }}
          initialFunnel={newClientFunnel}
          initialStageId={newClientStageId}
        />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-center">
        <h1 className="text-2xl font-bold">Клиенты</h1>
        <button
          onClick={() => setShowForm(true)}
          className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500 transition-colors"
        >
          + Новый клиент
        </button>
      </div>

      {/* Toolbar */}
      <div className="card flex flex-wrap gap-4 items-center">
        <div>
          <label className="text-sm text-slate-400 mr-2">Вид:</label>
          <select
            value={viewMode}
            onChange={(e) => {
              setViewMode(e.target.value as ViewMode);
            }}
            className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="table">Таблица</option>
            <option value="kanban">Канбан</option>
          </select>
        </div>

        {viewMode === 'table' && (
          <div>
            <label className="text-sm text-slate-400 mr-2">Статус:</label>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value as ClientStatus | 'all')}
              className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500"
            >
              <option value="all">Все</option>
              <option value={ClientStatus.LEAD}>Лид</option>
              <option value={ClientStatus.IN_PROGRESS}>В процессе</option>
              <option value={ClientStatus.COMPLETED}>Завершено</option>
            </select>
          </div>
        )}
      </div>

      {upcomingPayments.length > 0 && <div className="card border-amber-500/30 bg-amber-500/5">
        <h2 className="font-semibold text-amber-200 mb-2">Ближайшие и просроченные оплаты</h2>
        <div className="space-y-2">
          {upcomingPayments.slice(0, 5).map((payment) => <div key={payment.id} className="flex flex-wrap justify-between gap-2 text-sm">
            <span className={payment.status === 'overdue' ? 'text-rose-300' : 'text-slate-300'}>{payment.client_name} — {new Date(payment.due_date).toLocaleDateString('ru-RU')}</span>
            <span className="font-medium">{formatMoney(payment.amount-payment.paid_amount, baseCurrency)}</span>
          </div>)}
        </div>
      </div>}

      {/* Loading */}
      {loading && <div className="text-center py-12 text-slate-500">Загрузка...</div>}

      {/* Table View */}
      {!loading && viewMode === 'table' && (
        <div className="card p-0 overflow-x-auto">
          <table className="w-full min-w-[760px]">
            <thead className="bg-slate-800/60 border-b border-slate-800">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">ФИО</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Услуга</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Сумма ({currencySymbol(baseCurrency)})</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Статус</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Email</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Чек</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Действия</th>
              </tr>
            </thead>
            <tbody>
              {clients.length === 0 ? (
                <tr>
                  <td colSpan={7} className="px-6 py-8 text-center text-slate-500">
                    Нет клиентов
                  </td>
                </tr>
              ) : (
                clients.map((client) => (
                  <tr key={client.id} className="border-b border-slate-800/60 hover:bg-slate-800/30 transition-colors">
                    <td className="px-6 py-4 font-medium text-slate-200">{client.name}</td>
                    <td className="px-6 py-4 text-slate-400">{client.service || '-'}</td>
                    <td className="px-6 py-4 text-slate-300">
                      {client.contractAmount?.toLocaleString('ru-RU') || '-'}
                    </td>
                    <td className="px-6 py-4">
                      <span
                        className={`px-3 py-1 rounded-full text-xs font-medium ${
                          client.status === ClientStatus.LEAD
                            ? 'bg-blue-500/15 text-blue-300'
                            : client.status === ClientStatus.IN_PROGRESS
                            ? 'bg-amber-500/15 text-amber-300'
                            : 'bg-emerald-500/15 text-emerald-300'
                        }`}
                      >
                        {client.status === ClientStatus.LEAD && 'Лид'}
                        {client.status === ClientStatus.IN_PROGRESS && 'В процессе'}
                        {client.status === ClientStatus.COMPLETED && 'Завершено'}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-slate-400">{client.email || '-'}</td>
                    <td className="px-6 py-4">
                      {receipts[client.id] ? (
                        <button
                          type="button"
                          onClick={() => downloadReceipt(client.id)}
                          className="text-emerald-400 hover:text-emerald-300 text-sm"
                          title={receipts[client.id]}
                        >
                          Скачать чек
                        </button>
                      ) : <span className="text-slate-600 text-sm">Нет</span>}
                    </td>
                    <td className="px-6 py-4 space-x-2">
                      <button
                        onClick={() => setPaymentClient(client)}
                        className="text-emerald-400 hover:text-emerald-300 text-sm"
                      >
                        Платежи
                      </button>
                      <button
                        onClick={() => {
                          setSelectedClient(client);
                          setShowForm(true);
                        }}
                        className="text-blue-400 hover:text-blue-300 text-sm"
                      >
                        Редактировать
                      </button>
                      <button
                        onClick={() => handleDeleteClient(client.id)}
                        className="text-rose-400 hover:text-rose-300 text-sm"
                      >
                        Удалить
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}

      {!loading && viewMode === 'kanban' && (
        <FunnelKanban
          clients={kanbanBoard ? [...kanbanBoard.leads, ...kanbanBoard.inProgress, ...kanbanBoard.completed] : []}
          onEdit={(client) => { setSelectedClient(client); setShowForm(true); }}
          onCreate={(funnel, stageId) => {
            setNewClientFunnel(funnel);
            setNewClientStageId(stageId);
            setSelectedClient(null);
            setShowForm(true);
          }}
          onReload={loadData}
          onPayments={setPaymentClient}
          receipts={receipts}
          onDownloadReceipt={downloadReceipt}
        />
      )}
    </div>
  );
}

const funnelDefinitions: Array<{ funnel: Funnel; title: string; stages: FunnelStage[] }> = [
  { funnel: Funnel.SALES, title: 'Воронка продаж', stages: [
    { id: 1, name: 'Новый лид' }, { id: 2, name: 'Связались' }, { id: 3, name: 'Консультация' },
    { id: 4, name: 'Подбор программы' }, { id: 5, name: 'Предложение отправлено' },
  ] },
  { funnel: Funnel.SUPPORT, title: 'Воронка сопровождения', stages: [
    { id: 1, name: 'Договор подписан' }, { id: 2, name: 'Сбор документов' }, { id: 3, name: 'Подача на визу' },
    { id: 4, name: 'Виза получена' }, { id: 5, name: 'Билеты / логистика' }, { id: 6, name: 'Прибытие студента' },
  ] },
];

function FunnelKanban({
  clients,
  onEdit,
  onCreate,
  onReload,
  onPayments,
  receipts,
  onDownloadReceipt,
}: {
  clients: Client[];
  onEdit: (client: Client) => void;
  onCreate: (funnel: Funnel, stageId: number) => void;
  onReload: () => void;
  onPayments: (client: Client) => void;
  receipts: Record<number, string>;
  onDownloadReceipt: (clientId: number) => void;
}) {
  const { user } = useAuth();
  const baseCurrency = user?.base_currency_code || 'KZT';
  const [draggedClient, setDraggedClient] = useState<Client | null>(null);
  const [boardClients, setBoardClients] = useState<Client[]>(clients);
  const [message, setMessage] = useState<string | null>(null);

  useEffect(() => setBoardClients(clients), [clients]);

  const moveClient = async (funnel: Funnel, stageId: number) => {
    if (!draggedClient || (draggedClient.funnel === funnel && draggedClient.stageId === stageId)) return;
    const previous = draggedClient;
    const optimistic = { ...previous, funnel, stageId };
    setBoardClients((current) => current.map((client) => client.id === previous.id ? optimistic : client));
    setDraggedClient(null);
    try {
      await clientsApi.updateClientStage(previous.id, funnel, stageId);
      onReload();
    } catch {
      setBoardClients((current) => current.map((client) => client.id === previous.id ? previous : client));
      setMessage('Не удалось перевести клиента на новый этап');
      setTimeout(() => setMessage(null), 3500);
    }
  };

  return <div className="space-y-8">
    {message && <div className="p-3 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">{message}</div>}
    {funnelDefinitions.map(({ funnel, title, stages }) => <section key={funnel}>
      <h2 className="text-lg font-semibold text-slate-200 mb-3">{title}</h2>
      <div className="grid grid-cols-1 md:grid-cols-3 xl:grid-cols-5 gap-4">
        {stages.map((stage) => {
          const stageClients = boardClients.filter((client) => client.funnel === funnel && client.stageId === stage.id);
          return <div key={`${funnel}-${stage.id}`} className="card min-h-52 border-slate-700/70" onDragOver={(event) => event.preventDefault()} onDrop={() => moveClient(funnel, stage.id)}>
            <div className="flex items-start justify-between gap-2 mb-4">
              <h3 className="font-semibold text-sm text-slate-300">{stage.name} <span className="text-slate-500">({stageClients.length})</span></h3>
              <button type="button" title={`Добавить клиента в этап ${stage.name}`} onClick={() => onCreate(funnel, stage.id)} className="text-lg leading-none text-blue-300 hover:text-blue-200">+</button>
            </div>
            <div className="space-y-3">
              {stageClients.map((client) => <div key={client.id} draggable onDragStart={() => setDraggedClient(client)} onClick={() => onEdit(client)} className="bg-slate-800/70 border border-slate-700 p-3 rounded-lg cursor-grab hover:border-blue-500/50 transition-colors">
                <p className="font-medium text-sm text-slate-200">{client.name}</p>
                <p className="text-xs text-slate-500">{client.service || 'Без услуги'}</p>
                <p className="text-xs font-semibold text-blue-300 mt-1">{client.contractAmount != null ? formatMoney(client.contractAmount, baseCurrency) : '-'}</p>
                <button type="button" onClick={(event) => { event.stopPropagation(); onPayments(client); }} className="text-xs text-blue-400 hover:text-blue-300 mt-2 mr-3">Платежи</button>
                {receipts[client.id] && <button
                  type="button"
                  onClick={(event) => { event.stopPropagation(); onDownloadReceipt(client.id); }}
                  className="text-xs text-emerald-400 hover:text-emerald-300 mt-2"
                  title={receipts[client.id]}
                >Скачать чек</button>}
              </div>)}
            </div>
          </div>;
        })}
      </div>
    </section>)}
  </div>;
}
