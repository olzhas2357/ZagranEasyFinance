 # FinSight Accounting

Минимальная система учета доходов и расходов.

## Что есть

- регистрация и вход пользователей;
- добавление, изменение, удаление и фильтрация операций;
- типы операций: доход или расход;
- категории для продаж, услуг, офиса, аренды, коммунальных услуг, зарплаты, оборудования, маркетинга, транспорта, налогов и прочего;
- dashboard с доходом, расходами, прибылью, разбивкой расходов и cash flow.

## Запуск

Нужны Go 1.25+, Node.js 20+, npm и PostgreSQL.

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
