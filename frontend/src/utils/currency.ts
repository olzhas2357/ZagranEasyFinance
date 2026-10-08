export type SupportedCurrency = 'KZT' | 'KGS' | 'USD'

const symbols: Record<SupportedCurrency, string> = {
  KZT: '₸',
  KGS: 'с',
  USD: '$',
}

export function currencySymbol(currency: string): string {
  return symbols[currency as SupportedCurrency] || currency
}

export function formatMoney(value: number, currency = 'KZT', maximumFractionDigits = 2): string {
  const formatted = new Intl.NumberFormat('ru-RU', {
    minimumFractionDigits: 0,
    maximumFractionDigits,
  }).format(value)
  return `${currencySymbol(currency)} ${formatted}`
}
