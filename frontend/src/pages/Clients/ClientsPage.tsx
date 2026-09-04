// src/pages/Clients/ClientsPage.tsx

import { useEffect, useState } from 'react';
import { ClientStatus, type Client, type KanbanBoard } from '../../types/client';
import { clientsApi } from '../../api/clientsApi';
import { ClientForm } from '../../components/ClientForm';

type ViewMode = 'table' | 'kanban';

export default function ClientsPage() {
  const [clients, setClients] = useState<Client[]>([]);
  const [kanbanBoard, setKanbanBoard] = useState<KanbanBoard | null>(null);
  const [viewMode, setViewMode] = useState<ViewMode>('table');
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [selectedClient, setSelectedClient] = useState<Client | null>(null);
  const [statusFilter, setStatusFilter] = useState<ClientStatus | 'all'>('all');

  useEffect(() => {
    loadData();
  }, [statusFilter, viewMode]);

  const loadData = async () => {
    setLoading(true);
    try {
      if (viewMode === 'kanban') {
        const board = await clientsApi.getKanbanBoard();
        setKanbanBoard(board);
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
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Сумма (₸)</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Статус</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Email</th>
                <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Действия</th>
              </tr>
            </thead>
            <tbody>
              {clients.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-6 py-8 text-center text-slate-500">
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
                    <td className="px-6 py-4 space-x-2">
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

      {/* Kanban View */}
      {!loading && viewMode === 'kanban' && kanbanBoard && (
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {/* Leads Column */}
          <div className="card border-blue-500/20">
            <h3 className="font-semibold text-lg mb-4 text-blue-300">Лиды ({kanbanBoard.leads.length})</h3>
            <div className="space-y-3">
              {kanbanBoard.leads.map((client) => (
                <div
                  key={client.id}
                  className="bg-slate-800/70 border border-slate-700 p-3 rounded-lg cursor-pointer hover:border-blue-500/50 transition-colors"
                  onClick={() => {
                    setSelectedClient(client as any);
                    setShowForm(true);
                  }}
                >
                  <p className="font-medium text-sm text-slate-200">{client.name}</p>
                  <p className="text-xs text-slate-500">{client.service}</p>
                  <p className="text-xs font-semibold text-blue-600 mt-1">
                    {client.contractAmount?.toLocaleString('ru-RU')} ₸
                  </p>
                </div>
              ))}
            </div>
          </div>

          {/* In Progress Column */}
          <div className="card border-amber-500/20">
            <h3 className="font-semibold text-lg mb-4 text-amber-300">
              В процессе ({kanbanBoard.inProgress.length})
            </h3>
            <div className="space-y-3">
              {kanbanBoard.inProgress.map((client) => (
                <div
                  key={client.id}
                  className="bg-slate-800/70 border border-slate-700 p-3 rounded-lg cursor-pointer hover:border-amber-500/50 transition-colors"
                  onClick={() => {
                    setSelectedClient(client as any);
                    setShowForm(true);
                  }}
                >
                  <p className="font-medium text-sm text-slate-200">{client.name}</p>
                  <p className="text-xs text-slate-500">{client.service}</p>
                  <p className="text-xs font-semibold text-yellow-600 mt-1">
                    {client.contractAmount?.toLocaleString('ru-RU')} ₸
                  </p>
                </div>
              ))}
            </div>
          </div>

          {/* Completed Column */}
          <div className="card border-emerald-500/20">
            <h3 className="font-semibold text-lg mb-4 text-emerald-300">Завершено ({kanbanBoard.completed.length})</h3>
            <div className="space-y-3">
              {kanbanBoard.completed.map((client) => (
                <div
                  key={client.id}
                  className="bg-slate-800/70 border border-slate-700 p-3 rounded-lg cursor-pointer hover:border-emerald-500/50 transition-colors"
                  onClick={() => {
                    setSelectedClient(client as any);
                    setShowForm(true);
                  }}
                >
                  <p className="font-medium text-sm text-slate-200">{client.name}</p>
                  <p className="text-xs text-slate-500">{client.service}</p>
                  <p className="text-xs font-semibold text-green-600 mt-1">
                    {client.contractAmount?.toLocaleString('ru-RU')} ₸
                  </p>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
