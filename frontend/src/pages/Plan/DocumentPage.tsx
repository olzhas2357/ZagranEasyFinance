// src/pages/DocumentsPage.tsx

import { useState, useEffect } from 'react';
import { DocumentType, type DocumentResponse, type DocumentFilter } from '../../types/document';
import { documentsApi } from '../../api/documentsApi';
import { clientsApi } from '../../api/clientsApi';
import { DocumentForm } from '../../components/DocumentsForm';
import type { Client } from '../../types/client';
import { useAuth } from '../../context/AuthContext';
import { formatMoney as formatCurrency } from '../../utils/currency';

export function DocumentsPage() {
  const { user } = useAuth();
  const isManager = user?.role === 'manager';
  const [documents, setDocuments] = useState<DocumentResponse[]>([]);
  const [clients, setClients] = useState<Client[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [selectedDocument, setSelectedDocument] = useState<DocumentResponse | undefined>(undefined);
  const [typeFilter, setTypeFilter] = useState<DocumentType | 'all'>('all');
  const [statusFilter, setStatusFilter] = useState<string | 'all'>('all');
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null);

  const loadDocuments = async () => {
    setLoading(true);
    setError(null);
    try {
      const filter: DocumentFilter = {};
      if (typeFilter !== 'all') filter.type = typeFilter;
      if (statusFilter !== 'all') filter.status = statusFilter;
      const data = await documentsApi.getDocuments(filter);
      setDocuments(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load documents');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadDocuments();
  }, [typeFilter, statusFilter]);

  useEffect(() => {
    clientsApi
      .getClients()
      .then((data) => setClients(Array.isArray(data) ? data : []))
      .catch(() => setClients([]));
  }, []);

  const clientName = (id: number) => clients.find((c) => c.id === id)?.name || `#${id}`;

  const handleCreateNew = () => {
    setSelectedDocument(undefined);
    setShowForm(true);
  };

  const handleEdit = (document: DocumentResponse) => {
    setSelectedDocument(document);
    setShowForm(true);
  };

  const handleFormSuccess = () => {
    setShowForm(false);
    setSelectedDocument(undefined);
    loadDocuments();
  };

  const handleFormCancel = () => {
    setShowForm(false);
    setSelectedDocument(undefined);
  };

  const handleDelete = async (id: number) => {
    try {
      await documentsApi.deleteDocument(id);
      setDeleteConfirm(null);
      loadDocuments();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete document');
    }
  };

  const handleDownload = async (doc: DocumentResponse) => {
    try {
      const blob = await documentsApi.downloadFile(doc.id);
      const url = window.URL.createObjectURL(blob);
      const a = window.document.createElement('a');
      a.href = url;
      a.download = doc.file_name || `document-${doc.id}`;
      a.click();
      window.URL.revokeObjectURL(url);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to download file');
    }
  };

  const getDocumentTypeLabel = (type: DocumentType): string => {
    switch (type) {
      case DocumentType.CONTRACT:
        return 'Договор';
      case DocumentType.ACCOUNT:
        return 'Счёт';
      case DocumentType.ACT:
        return 'Акт';
      case DocumentType.INVOICE:
        return 'Счёт-фактура';
      default:
        return type;
    }
  };

  const getStatusLabel = (status: string): string => {
    switch (status) {
      case 'draft':
        return 'Черновик';
      case 'sent':
        return 'Отправлен';
      case 'paid':
        return 'Оплачен';
      case 'cancelled':
        return 'Отменён';
      case 'partially_paid':
        return 'Частично оплачено';
      default:
        return status;
    }
  };

  const getStatusColor = (status: string): string => {
    switch (status) {
      case 'draft':
        return 'bg-slate-700/60 text-slate-300';
      case 'sent':
        return 'bg-blue-500/15 text-blue-300';
      case 'paid':
        return 'bg-emerald-500/15 text-emerald-300';
      case 'cancelled':
        return 'bg-rose-500/15 text-rose-300';
      case 'partially_paid':
        return 'bg-amber-500/15 text-amber-300';
      default:
        return 'bg-slate-700/60 text-slate-300';
    }
  };

  const formatMoney = (value: number) => formatCurrency(value, user?.base_currency_code || 'KZT', 2);

  const inputClass =
    'w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500';
  const labelClass = 'block text-sm font-medium text-slate-300 mb-2';

  if (showForm) {
    return (
      <div className="space-y-6">
        <DocumentForm
          document={selectedDocument}
          onSuccess={handleFormSuccess}
          onCancel={handleFormCancel}
        />
      </div>
    );
  }
  // http://localhost:5173/documents
  // This page manages contracts, acts, and invoices.

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold mb-1">Документы</h1>
        <p className="text-sm text-slate-400">{isManager ? 'Договоры клиентов, закреплённых за вами' : 'Управление договорами, счетами, актами и счётами-фактурами'}</p>
      </div>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* Filters and Action */}
      <div className="card flex flex-col md:flex-row gap-4 items-end justify-between">
        <div className="flex gap-4 flex-1">
          {!isManager && (
            <div className="flex-1">
              <label className={labelClass}>Тип документа</label>
              <select
                value={typeFilter}
                onChange={(e) => setTypeFilter(e.target.value as DocumentType | 'all')}
                className={inputClass}
              >
                <option value="all">Все</option>
                <option value={DocumentType.CONTRACT}>Договор</option>
                <option value={DocumentType.ACCOUNT}>Счёт</option>
                <option value={DocumentType.ACT}>Акт</option>
                <option value={DocumentType.INVOICE}>Счёт-фактура</option>
              </select>
            </div>
          )}

          <div className="flex-1">
            <label className={labelClass}>Статус</label>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className={inputClass}
            >
              <option value="all">Все</option>
              <option value="draft">Черновик</option>
              <option value="sent">Отправлен</option>
              <option value="paid">Оплачен</option>
              <option value="partially_paid">Частично оплачен</option>
              <option value="cancelled">Отменён</option>
            </select>
          </div>
        </div>

        <button
          onClick={handleCreateNew}
          className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500 whitespace-nowrap"
        >
          {isManager ? '+ Загрузить договор' : '+ Новый документ'}
        </button>
      </div>

      {/* Documents Table */}
      <div className="card p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-slate-500">Загрузка документов...</div>
        ) : documents.length === 0 ? (
          <div className="p-8 text-center text-slate-500">Нет документов для отображения</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-slate-800/60 border-b border-slate-800">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Номер</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Тип</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Клиент</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Сумма</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Дата</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Статус</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Файл</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Действия</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {documents.map((doc) => (
                  <tr key={doc.id} className="hover:bg-slate-800/30 transition-colors">
                    <td className="px-6 py-3 text-slate-200 font-medium">{doc.number}</td>
                    <td className="px-6 py-3">
                      <span className="px-3 py-1 bg-blue-500/15 text-blue-300 rounded-full text-xs font-medium">
                        {getDocumentTypeLabel(doc.type)}
                      </span>
                    </td>
                    <td className="px-6 py-3 text-slate-400">{clientName(doc.client_id)}</td>
                    <td className="px-6 py-3 text-slate-200 font-medium">{formatMoney(doc.amount)}</td>
                    <td className="px-6 py-3 text-slate-400">{doc.date}</td>
                    <td className="px-6 py-3">
                      <span className={`px-3 py-1 rounded-full text-xs font-medium ${getStatusColor(doc.status)}`}>
                        {getStatusLabel(doc.status)}
                      </span>
                    </td>
                    <td className="px-6 py-3">
                      {doc.file_name ? (
                        <button
                          onClick={() => handleDownload(doc)}
                          className="text-blue-400 hover:underline"
                          title={doc.file_name}
                        >
                          📎 Скачать
                        </button>
                      ) : (
                        <span className="text-slate-600">—</span>
                      )}
                    </td>
                    <td className="px-6 py-3 space-x-2">
                      <button
                        onClick={() => handleEdit(doc)}
                        className="text-sm px-2 py-1 bg-blue-500/15 text-blue-300 rounded hover:bg-blue-500/25"
                      >
                        Редакт.
                      </button>
                      {!isManager && (
                        <button
                          onClick={() => setDeleteConfirm(doc.id)}
                          className="text-sm px-2 py-1 bg-rose-500/15 text-rose-300 rounded hover:bg-rose-500/25"
                        >
                          Удалить
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Delete Confirmation Modal */}
      {deleteConfirm !== null && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card max-w-sm mx-auto">
            <h3 className="text-lg font-bold text-slate-100 mb-4">Удалить документ?</h3>
            <p className="text-slate-400 mb-6">Это действие нельзя будет отменить.</p>
            <div className="flex gap-4 justify-end">
              <button
                onClick={() => setDeleteConfirm(null)}
                className="px-4 py-2 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
              >
                Отмена
              </button>
              <button
                onClick={() => handleDelete(deleteConfirm)}
                className="px-4 py-2 bg-rose-600 text-white rounded-lg font-medium hover:bg-rose-500"
              >
                Удалить
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
