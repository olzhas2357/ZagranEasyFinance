// src/components/ClientForm.tsx

import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react';
import { ClientStatus, Funnel, type Client, type CreateClientRequest, type UpdateClientRequest } from '../types/client';
import { clientsApi } from '../api/clientsApi';
import { useAuth } from '../context/AuthContext';
import { currencySymbol } from '../utils/currency';
import { managersApi, type Manager } from '../api/managersApi';

interface ClientFormProps {
  client?: Client;
  onSuccess?: () => void;
  onCancel?: () => void;
  initialFunnel?: Funnel;
  initialStageId?: number;
}

export function ClientForm({ client, onSuccess, onCancel, initialFunnel = Funnel.SALES, initialStageId = 1 }: ClientFormProps) {
  const { user } = useAuth();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [managers, setManagers] = useState<Manager[]>([]);
  const [managersError, setManagersError] = useState<string | null>(null);
  const [managerId, setManagerId] = useState<number | null>(client?.responsibleManagerId ?? null);
  const [commissionPercent, setCommissionPercent] = useState<string>(client?.commissionPercent?.toString() ?? '');
  const [receiptFile, setReceiptFile] = useState<File | null>(null);
  const [createdClientId, setCreatedClientId] = useState<number | null>(null);
  const [formData, setFormData] = useState<Partial<Client>>(
    client || {
      name: '',
      phone: '',
      email: '',
      service: '',
      contractAmount: 0,
      initialDeposit: 0,
      partner: '',
      partnerCommission: 0,
      status: ClientStatus.LEAD,
      funnel: initialFunnel,
      stageId: initialStageId,
    }
  );

  useEffect(() => {
    managersApi.listActive()
      .then(setManagers)
      .catch(() => setManagersError('Не удалось загрузить список менеджеров'));
  }, []);

  const handleChange = (e: ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { name, value } = e.target;

    setFormData((prev) => ({
      ...prev,
      [name]:
        name === 'contractAmount' ||
        name === 'initialDeposit' ||
        name === 'partnerCommission'
          ? parseFloat(value) || 0
          : value,
    }));
  };

  const handleDateChange = (name: string, value: string) => {
    setFormData((prev) => ({
      ...prev,
      [name]: value ? new Date(value) : null,
    }));
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      let savedClient: Client;
      if (client?.id || createdClientId) {
        const updateData: UpdateClientRequest = {
          name: formData.name,
          phone: formData.phone,
          email: formData.email,
          service: formData.service,
          contractAmount: formData.contractAmount,
          initialDeposit: formData.initialDeposit,
          initialDepositDate: formData.initialDepositDate,
          nextPaymentDate: formData.nextPaymentDate,
          partner: formData.partner,
          partnerCommission: formData.partnerCommission,
          status: formData.status as ClientStatus,
          funnel: formData.funnel,
          stageId: formData.stageId,
        };
        savedClient = await clientsApi.updateClient(client?.id ?? createdClientId!, updateData);
      } else {
        const createData: CreateClientRequest = {
          name: formData.name || '',
          phone: formData.phone,
          email: formData.email,
          service: formData.service,
          contractAmount: formData.contractAmount,
          initialDeposit: formData.initialDeposit,
          initialDepositDate: formData.initialDepositDate,
          nextPaymentDate: formData.nextPaymentDate,
          partner: formData.partner,
          partnerCommission: formData.partnerCommission,
          funnel: formData.funnel || initialFunnel,
          stageId: formData.stageId || initialStageId,
          status: formData.status as ClientStatus,
        };
        savedClient = await clientsApi.createClient(createData);
        setCreatedClientId(savedClient.id);
      }
      if (receiptFile) {
        await clientsApi.uploadReceipt(savedClient.id, receiptFile);
      }
      await clientsApi.assignManager(
        savedClient.id,
        managerId,
        commissionPercent === '' ? undefined : Number(commissionPercent),
      );
      onSuccess?.();
    } catch (err) {
      const serverMessage =
        typeof (err as { response?: { data?: unknown } })?.response?.data === 'string'
          ? ((err as { response: { data: string } }).response.data).trim()
          : '';
      setError(serverMessage || (err instanceof Error ? err.message : 'An error occurred'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="card space-y-6">
      <h2 className="text-xl font-semibold">
        {client ? 'Редактировать клиента' : 'Новый клиент'}
      </h2>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* ФИО клиента */}
      <div>
        <label className="block text-sm font-medium text-slate-300 mb-1.5">
          ФИО клиента *
        </label>
        <input
          type="text"
          name="name"
          value={formData.name || ''}
          onChange={handleChange}
          placeholder="Например, Айдана Садыкова"
          required
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
        />
      </div>

      {/* Телефон и Email */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Телефон / WhatsApp
          </label>
          <input
            type="tel"
            name="phone"
            value={formData.phone || ''}
            onChange={handleChange}
            placeholder="+7 700 000 00 00"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Email
          </label>
          <input
            type="email"
            name="email"
            value={formData.email || ''}
            onChange={handleChange}
            placeholder="client@mail.kz"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {/* Услуга */}
      <div>
        <label className="block text-sm font-medium text-slate-300 mb-1.5">
          Услуга
        </label>
        <input
          type="text"
          name="service"
          value={formData.service || ''}
          onChange={handleChange}
          placeholder="Например, Языковые курсы"
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
        />
      </div>

      {/* Сумма договора и Первоначальный взнос */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Сумма договора ({currencySymbol(user?.base_currency_code || 'KZT')})
          </label>
          <input
            type="number"
            name="contractAmount"
            value={formData.contractAmount || 0}
            onChange={handleChange}
            step="0.01"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Первоначальный взнос ({currencySymbol(user?.base_currency_code || 'KZT')})
          </label>
          <input
            type="number"
            name="initialDeposit"
            value={formData.initialDeposit || 0}
            onChange={handleChange}
            step="0.01"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {/* Даты */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Дата первоначального взноса
          </label>
          <input
            type="date"
            value={
              formData.initialDepositDate
                ? new Date(formData.initialDepositDate).toISOString().split('T')[0]
                : ''
            }
            onChange={(e) => handleDateChange('initialDepositDate', e.target.value)}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Следующий платеж
          </label>
          <input
            type="date"
            value={
              formData.nextPaymentDate
                ? new Date(formData.nextPaymentDate).toISOString().split('T')[0]
                : ''
            }
            onChange={(e) => handleDateChange('nextPaymentDate', e.target.value)}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      <div>
        <label className="block text-sm font-medium text-slate-300 mb-1.5">
          Чек об оплате {Number(formData.initialDeposit || 0) > 0 && !client ? '*' : ''}
        </label>
        <input
          type="file"
          accept="application/pdf,image/jpeg,image/png,image/webp"
          required={Number(formData.initialDeposit || 0) > 0 && !client && !createdClientId}
          onChange={(event) => setReceiptFile(event.target.files?.[0] ?? null)}
          className="block w-full text-sm text-slate-400 file:mr-4 file:rounded-lg file:border-0 file:bg-blue-600 file:px-4 file:py-2.5 file:text-sm file:font-medium file:text-white hover:file:bg-blue-500"
        />
        <p className="text-xs text-slate-500 mt-1.5">PDF, JPEG, PNG или WEBP, не более 10 МБ. При замене старый чек будет удалён.</p>
      </div>

      {/* Партнер и комиссия */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Партнер
          </label>
          <input
            type="text"
            name="partner"
            value={formData.partner || ''}
            onChange={handleChange}
            placeholder="Без партнера"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Комиссия партнера (%)
          </label>
          <input
            type="number"
            name="partnerCommission"
            value={formData.partnerCommission || 0}
            onChange={handleChange}
            step="0.01"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {/* Статус */}
      <div>
        <label className="block text-sm font-medium text-slate-300 mb-1.5">
          Статус
        </label>
        <select
          name="status"
          value={formData.status || ClientStatus.LEAD}
          onChange={handleChange}
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
        >
          <option value={ClientStatus.LEAD}>Лид</option>
          <option value={ClientStatus.IN_PROGRESS}>В процессе</option>
          <option value={ClientStatus.COMPLETED}>Завершено</option>
        </select>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">Ответственный менеджер</label>
          <select
            value={managerId ?? ''}
            onChange={(e) => setManagerId(e.target.value ? Number(e.target.value) : null)}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100"
          >
            <option value="">Без менеджера</option>
            {managers.map((manager) => <option key={manager.id} value={manager.id}>{manager.name}</option>)}
          </select>
          {managersError && <p className="text-xs text-rose-300 mt-1.5">{managersError}</p>}
          {!managersError && managers.length === 0 && <p className="text-xs text-slate-500 mt-1.5">Активных менеджеров пока нет</p>}
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">Комиссия менеджера (%)</label>
          <input
            type="number"
            min="0"
            max="100"
            step="0.01"
            value={commissionPercent}
            placeholder={managerId ? String(managers.find((manager) => manager.id === managerId)?.commission_percent_default ?? '') : 'По умолчанию'}
            onChange={(e) => setCommissionPercent(e.target.value)}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100"
          />
        </div>
      </div>

      {/* Кнопки */}
      <div className="flex gap-4 pt-6">
        <button
          type="submit"
          disabled={loading}
          className="flex-1 px-6 py-3 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          {loading ? 'Сохранение...' : client ? 'Обновить' : 'Добавить клиента'}
        </button>
        {onCancel && (
          <button
            type="button"
            onClick={onCancel}
            className="flex-1 px-6 py-3 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
          >
            Отмена
          </button>
        )}
      </div>
    </form>
  );
}
