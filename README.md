 # FinSight Accounting

Минимальная система учета доходов и расходов.

## Что есть

- вход пользователей;
- добавление, изменение, удаление и фильтрация операций;
- типы операций: доход или расход;
- категории для продаж, услуг, офиса, аренды, коммунальных услуг, зарплаты, оборудования, маркетинга, транспорта, налогов и прочего;
- dashboard с доходом, расходами, прибылью, разбивкой расходов и cash flow.

## Запуск

Нужны Go 1.25+, Node.js 20+, npm и PostgreSQL. Публичная регистрация отключена.

1. Создайте базу PostgreSQL и примените `migrations/001_init.sql`.
2. Запустите backend из корня:

```bash
export DATABASE_URL='postgres://user:password@localhost:5432/finsight?sslmode=disable'
export JWT_SECRET='change-me'
go run ./cmd
```

3. В другом терминале запустите frontend:

```bash
cd frontend
npm install
npm run dev
```

Frontend: http://localhost:5173. Backend: http://localhost:8080.

Чтобы создать первого пользователя в новой базе:

```bash
go run ./cmd/create-user user@example.com 'strong-password' Иван Иванов
```

## Деплой

Для Railway создайте PostgreSQL и backend-сервис из этого репозитория. В backend задайте:

- `DATABASE_URL` — Railway подставляет его от PostgreSQL;
- `JWT_SECRET` — длинная случайная строка;
- `CORS_ORIGINS` — адрес Vercel без завершающего `/`;
- `PORT` — Railway подставляет автоматически.

Для Vercel укажите корень репозитория и переменную сборки:

```text
VITE_API_URL=https://ваш-backend.up.railway.app/api
```

Файл `vercel.json` уже настроен на сборку каталога `frontend`, а `railway.json` — на сборку Go backend.
