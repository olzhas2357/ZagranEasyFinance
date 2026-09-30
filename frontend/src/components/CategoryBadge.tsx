const CATEGORY_COLORS: Record<string, string> = {
  Продажи: 'bg-emerald-500/20 text-emerald-300',
	'Оплата клиента': 'bg-emerald-500/20 text-emerald-300',
	'Получено от клиентов': 'bg-emerald-500/20 text-emerald-300',
	'Первоначальная оплата клиента': 'bg-emerald-500/20 text-emerald-300',
  Услуги: 'bg-teal-500/20 text-teal-300',
  Офис: 'bg-sky-500/20 text-sky-300',
  Аренда: 'bg-blue-500/20 text-blue-300',
  'Коммунальные услуги': 'bg-yellow-500/20 text-yellow-300',
  Зарплата: 'bg-emerald-500/20 text-emerald-300',
  Оборудование: 'bg-cyan-500/20 text-cyan-300',
  Маркетинг: 'bg-pink-500/20 text-pink-300',
  Транспорт: 'bg-blue-500/20 text-blue-300',
  Налоги: 'bg-amber-500/20 text-amber-300',
  Прочее: 'bg-slate-600/40 text-slate-300',
}

export default function CategoryBadge({ category }: { category: string }) {
  const cls = CATEGORY_COLORS[category] ?? CATEGORY_COLORS.Прочее
  return (
    <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${cls}`}>
      {category}
    </span>
  )
}
