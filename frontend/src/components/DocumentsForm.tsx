// src/components/DocumentForm.tsx

import { useState, useEffect } from 'react';
import { documentsApi, getDocumentError } from '../api/documentsApi';
import { useAuth } from '../context/AuthContext';
import { currencySymbol } from '../utils/currency';
import { clientsApi } from '../api/clientsApi';
import { managersApi } from '../api/managersApi';
import { DocumentType, type CreateDocumentRequest, type DocumentResponse, type UpdateDocumentRequest } from '../types/document';
import type { Client } from '../types/client';

interface DocumentFormProps {
  document?: DocumentResponse;
  onSuccess: () => void;
  onCancel: () => void;
}

const inputClass =
  'w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500';
const labelClass = 'block text-sm font-medium text-slate-300 mb-1.5';

export function DocumentForm({ document, onSuccess, onCancel }: DocumentFormProps) {
  const { user } = useAuth();
  const isManager = user?.role === 'manager';
  const [clients, setClients] = useState<Client[]>([]);
  const [clientId, setClientId] = useState<number>(document?.client_id || 0);
  const [type, setType] = useState<DocumentType>(document?.type || (isManager ? DocumentType.CONTRACT : DocumentType.INVOICE));
  const [number, setNumber] = useState(document?.number || '');
  const [amount, setAmount] = useState<number>(document?.amount || 0);
  const [date, setDate] = useState(document?.date || '');
  const [description, setDescription] = useState(document?.description || '');
  const [status, setStatus] = useState(document?.status || 'draft');
  const [file, setFile] = useState<File | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const isEditMode = !!document;
  const pageTitle = isEditMode ? 'Редактировать документ' : isManager ? 'Загрузить договор' : 'Новый документ';

  useEffect(() => {
    let cancelled = false;
    const loadClients = async () => {
      try {
        const data = await clientsApi.getClients();
        let availableClients = Array.isArray(data) ? data : [];
        if (isManager) {
          const managers = await managersApi.listActive();
          const managerId = managers[0]?.id;
          availableClients = managerId
            ? availableClients.filter((client) => client.responsibleManagerId === managerId)
            : [];
        }
        if (!cancelled) setClients(availableClients);
      } catch {
        if (!cancelled) setClients([]);
      }
    };
    void loadClients();
    return () => { cancelled = true; };
  }, [isManager]);

  const handleDateChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setDate(e.target.value);
  };

  const handleAmountChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const value = parseFloat(e.target.value) || 0;
    setAmount(value);
  };

  const handleDownloadCurrentFile = async () => {
    if (!document?.file_name) return;
    try {
      const blob = await documentsApi.downloadFile(document.id);
      const url = window.URL.createObjectURL(blob);
      const link = window.document.createElement('a');
      link.href = url;
      link.download = document.file_name;
      link.click();
      window.setTimeout(() => window.URL.revokeObjectURL(url), 1000);
    } catch (err) {
      setError(getDocumentError(err, 'Не удалось скачать файл'));
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!isEditMode && !clientId) {
      setError('Выберите клиента');
      return;
    }
    if (isManager && !isEditMode && !file) {
      setError('Прикрепите файл договора');
      return;
    }

    setLoading(true);
    setError(null);

    try {
      let docId = document?.id;
      if (isEditMode && document) {
        const updateReq: UpdateDocumentRequest = {
          type: isManager ? DocumentType.CONTRACT : type,
          number,
          amount,
          date,
          description,
          ...(!isManager ? { status } : {}),
        };
        await documentsApi.updateDocument(document.id, updateReq);
      } else {
        const createReq: CreateDocumentRequest = {
          client_id: clientId,
          type: isManager ? DocumentType.CONTRACT : type,
          number,
          amount,
          date,
          description,
        };
        const created = await documentsApi.createDocument(createReq);
        docId = created.id;
      }

      if (file && docId) {
        await documentsApi.attachFile(docId, file);
      }

      onSuccess();
    } catch (err) {
      setError(getDocumentError(err, 'Не удалось сохранить документ'));
    } finally {
      setLoading(false);
    }
  };

  const getDocumentTypeLabel = (dtype: DocumentType): string => {
    switch (dtype) {
      case DocumentType.CONTRACT:
        return 'Договор';
      case DocumentType.ACCOUNT:
        return 'Счёт';
      case DocumentType.ACT:
        return 'Акт';
      case DocumentType.INVOICE:
        return 'Счёт-фактура';
      default:
        return dtype;
    }
  };

  return (
    <form onSubmit={handleSubmit} className="card space-y-6 max-w-2xl">
      <h2 className="text-xl font-semibold">{pageTitle}</h2>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* Client */}
      <div>
        <label className={labelClass}>Клиент *</label>
        {isEditMode ? (
          <input
            type="text"
            disabled
            value={clients.find((c) => c.id === clientId)?.name || `ID ${clientId}`}
            className={`${inputClass} opacity-60`}
          />
        ) : (
          <select
            value={clientId}
            onChange={(e) => setClientId(parseInt(e.target.value, 10) || 0)}
            required
            className={inputClass}
          >
            <option value={0}>Выберите клиента</option>
            {clients.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        )}
        {!isEditMode && clients.length === 0 && (
          <p className="text-sm text-slate-500 mt-1.5">{isManager ? 'Нет закреплённых за вами клиентов' : 'Нет клиентов — сначала добавьте клиента на странице «Клиенты»'}</p>
        )}
      </div>

      {/* Document Type */}
      {isManager ? (
        <div className="rounded-lg border border-blue-500/20 bg-blue-500/10 px-4 py-3 text-sm text-blue-200">
          Загружается договор по выбранному клиенту.
        </div>
      ) : (
        <div>
          <label className={labelClass}>Тип документа *</label>
          <select value={type} onChange={(e) => setType(e.target.value as DocumentType)} className={inputClass}>
            <option value={DocumentType.CONTRACT}>{getDocumentTypeLabel(DocumentType.CONTRACT)}</option>
            <option value={DocumentType.ACCOUNT}>{getDocumentTypeLabel(DocumentType.ACCOUNT)}</option>
            <option value={DocumentType.ACT}>{getDocumentTypeLabel(DocumentType.ACT)}</option>
            <option value={DocumentType.INVOICE}>{getDocumentTypeLabel(DocumentType.INVOICE)}</option>
          </select>
        </div>
      )}

      {/* Document Number and Amount */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className={labelClass}>Номер документа *</label>
          <input
            type="text"
            value={number}
            onChange={(e) => setNumber(e.target.value)}
            required
            className={inputClass}
            placeholder="Введите номер документа"
          />
        </div>
        <div>
          <label className={labelClass}>Сумма ({currencySymbol(user?.base_currency_code || 'KZT')}) *</label>
          <input
            type="number"
            step="0.01"
            value={amount || ''}
            onChange={handleAmountChange}
            required
            className={inputClass}
            placeholder="Введите сумму"
          />
        </div>
      </div>

      {/* Date */}
      <div>
        <label className={labelClass}>Дата *</label>
        <input type="date" value={date} onChange={handleDateChange} required className={inputClass} />
      </div>

      {/* Description */}
      <div>
        <label className={labelClass}>Описание</label>
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className={`${inputClass} resize-none`}
          rows={4}
          placeholder="Введите описание документа"
        />
      </div>

      {/* Attached file (PDF/scan) */}
      <div>
        <label className={labelClass}>Файл (PDF, DOC, DOCX, JPEG, PNG, WEBP до 10МБ)</label>
        {document?.file_name && !file && (
          <p className="text-sm text-slate-400 mb-2">
            Текущий файл:{' '}
            <button type="button" onClick={handleDownloadCurrentFile} className="text-blue-400 hover:underline">
              {document.file_name}
            </button>
            {' '}— выберите новый файл ниже, чтобы заменить
          </p>
        )}
        <input
          type="file"
          accept="application/pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document,.doc,.docx,image/jpeg,image/png,image/webp"
          onChange={(e) => setFile(e.target.files?.[0] || null)}
          className="w-full text-sm text-slate-300 file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:bg-blue-500/15 file:text-blue-300 hover:file:bg-blue-500/25"
        />
      </div>

      {/* Status (only shown in edit mode) */}
      {isEditMode && !isManager && (
        <div>
          <label className={labelClass}>Статус</label>
          <select value={status} onChange={(e) => setStatus(e.target.value)} className={inputClass}>
            <option value="draft">Черновик</option>
            <option value="sent">Отправлен</option>
            <option value="partially_paid">Частично оплачен</option>
            <option value="paid">Оплачен</option>
            <option value="cancelled">Отменён</option>
          </select>
        </div>
      )}

      {/* Buttons */}
      <div className="flex gap-4 pt-6 border-t border-slate-800">
        <button
          type="submit"
          disabled={loading}
          className="flex-1 px-6 py-3 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          {loading ? 'Сохранение...' : isManager ? 'Сохранить договор' : 'Сохранить'}
        </button>
        <button
          type="button"
          onClick={onCancel}
          disabled={loading}
          className="flex-1 px-6 py-3 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
        >
          Отмена
        </button>
      </div>
    </form>
  );
}
