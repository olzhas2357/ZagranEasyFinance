# 🎯 Universal Prompt Template for Creating New Modules

Используйте этот prompt как шаблон для генерации кода для любого модуля. Просто замените переменные на ваши значения.

---

## 📝 Template Prompt for Employees Module

```
Создай полный production-ready модуль EMPLOYEES для ZagranEasyFinance.

TECH STACK:
- Backend: Go с chi router, PostgreSQL
- Frontend: Vite + React + TypeScript, Tailwind CSS
- Архитектура: model → repository → service → handler (как Client модуль)

МОДУЛЬ: Employees (Сотрудники)

СТРУКТУРА ДАННЫХ:
```go
type Employee struct {
    ID            int       `db:"id" json:"id"`
    UserID        int       `db:"user_id" json:"user_id"`
    Name          string    `db:"name" json:"name"`
    Email         string    `db:"email" json:"email"`
    Position      string    `db:"position" json:"position"`        // "Developer", "Manager", "Sales"
    Role          string    `db:"role" json:"role"`                // "staff", "manager", "admin"
    HireDate      time.Time `db:"hire_date" json:"hire_date"`
    DefaultSalary float64   `db:"default_salary" json:"default_salary"`
    Status        string    `db:"status" json:"status"`            // "active", "inactive", "on_leave"
    CreatedAt     time.Time `db:"created_at" json:"created_at"`
    UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}
```

API ENDPOINTS:
- GET    /api/employees          (list with filters)
- POST   /api/employees          (create)
- GET    /api/employees/{id}     (get single)
- PATCH  /api/employees/{id}     (update)
- DELETE /api/employees/{id}     (delete)
- GET    /api/employees?status=active&role=manager  (filter)

BACKEND FILES TO CREATE:
1. backend-employee-model.go
   - Employee struct с 11 полями
   - EmployeeStatus constants
   - CreateEmployeeRequest DTO
   - UpdateEmployeeRequest DTO
   - EmployeeResponse DTO

2. backend-employee-repository.go
   - interface Repository с методами
   - CreateEmployee()
   - GetEmployeeByID()
   - GetEmployees() with filters
   - UpdateEmployee()
   - DeleteEmployee()
   - GetEmployeesByRole()
   - GetEmployeesByStatus()

3. backend-employee-service.go
   - interface Service
   - CreateEmployee() - валидация
   - GetEmployee()
   - GetEmployees()
   - UpdateEmployee()
   - DeleteEmployee()

4. backend-employee-handler.go
   - RegisterRoutes() для chi router
   - CreateEmployee handler
   - GetEmployees handler (с query params для фильтрации)
   - GetEmployee handler
   - UpdateEmployee handler
   - DeleteEmployee handler

FRONTEND FILES TO CREATE:
1. frontend-vite-employee-types.ts
   - EmployeeRole enum
   - EmployeeStatus enum
   - Employee interface
   - CreateEmployeeRequest interface
   - UpdateEmployeeRequest interface
   - EmployeeFilter interface

2. frontend-vite-employee-api.ts
   - EmployeesApiClient class
   - createEmployee()
   - getEmployees(status?, role?)
   - getEmployee(id)
   - updateEmployee(id, data)
   - deleteEmployee(id)

3. frontend-vite-EmployeeForm.tsx
   - React компонент для создания/редактирования
   - Поля: name, email, position, role, hireDate, defaultSalary, status
   - Submit с обработкой ошибок
   - Loading state на кнопке

4. frontend-vite-EmployeesPage.tsx
   - Главная страница списка сотрудников
   - Table view с колонками: name, position, role, status, email, actions
   - Buttons: + Add, Edit, Delete
   - Filters: по status, по role
   - Loading state при загрузке

DATABASE:
- migration-create-employees-table.sql
- Таблица: id, user_id, name, email, position, role, hire_date, default_salary, status, created_at, updated_at
- Индексы: user_id, status, role, created_at
- Триггер для updated_at
- CHECK constraints для role и status

ТРЕБОВАНИЯ:
- Копируй паттерн ровно как Client модуль
- Все методы должны принимать context
- Обработка ошибок на backend и frontend
- TypeScript на frontend (no any типов)
- Комментарии на английском
- CORS для localhost:5173
- JWT авторизация через middleware
- Многопользовательская изоляция (user_id)

Создай все 8 файлов (4 backend + 4 frontend) + 1 SQL миграция.
```

---

## 📝 Template Prompt for Salaries Module

```
Создай полный production-ready модуль SALARIES для ZagranEasyFinance.

TECH STACK:
- Backend: Go с chi router, PostgreSQL
- Frontend: Vite + React + TypeScript, Tailwind CSS
- Архитектура: model → repository → service → handler

МОДУЛЬ: Salaries (Зарплаты)

СТРУКТУРА ДАННЫХ:
```go
type Salary struct {
    ID             int       `db:"id" json:"id"`
    UserID         int       `db:"user_id" json:"user_id"`
    EmployeeID     int       `db:"employee_id" json:"employee_id"`     // FOREIGN KEY
    Month          time.Time `db:"month" json:"month"`                 // День первого числа месяца (2026-01-01)
    BaseSalary     float64   `db:"base_salary" json:"base_salary"`
    ClientPayments float64   `db:"client_payments" json:"client_payments"` // Платежи от клиентов
    Bonus          float64   `db:"bonus" json:"bonus"`                 // Вычисляется автоматически (10% от ClientPayments)
    Deductions     float64   `db:"deductions" json:"deductions"`       // Налоги, взносы
    TotalSalary    float64   `db:"total_salary" json:"total_salary"`   // ИТОГО = Base + Bonus - Deductions
    Status         string    `db:"status" json:"status"`               // "draft", "approved", "paid"
    CreatedAt      time.Time `db:"created_at" json:"created_at"`
    UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}
```

ФОРМУЛА РАСЧЕТА:
```
Bonus = ClientPayments * 0.10  (10% от платежей клиентов)
TotalSalary = BaseSalary + Bonus - Deductions
```

API ENDPOINTS:
- GET    /api/salaries              (list with filters)
- POST   /api/salaries              (create one)
- GET    /api/salaries/{id}         (get single)
- PATCH  /api/salaries/{id}         (update)
- DELETE /api/salaries/{id}         (delete)
- POST   /api/salaries/calculate    (автоматически рассчитать ВСЕ за месяц)
- PATCH  /api/salaries/{id}/approve (одобрить)
- PATCH  /api/salaries/{id}/pay     (отметить как оплачено)
- GET    /api/salaries/report?month=2026-01  (месячный отчет)

BACKEND FILES:
1. backend-salary-model.go
   - Salary struct (11 полей)
   - SalaryStatus constants ("draft", "approved", "paid")
   - CreateSalaryRequest DTO
   - UpdateSalaryRequest DTO
   - SalaryResponse DTO
   - CalculateSalaryRequest для POST /calculate

2. backend-salary-repository.go
   - CreateSalary()
   - GetSalaryByID()
   - GetSalaries() with filters
   - UpdateSalary()
   - DeleteSalary()
   - GetSalariesByMonth()
   - GetSalariesByStatus()
   - UpdateSalaryStatus()

3. backend-salary-service.go
   - CreateSalary() - авто рассчитывает Bonus и Total
   - CalculateMonthlySalaries(month) - для всех сотрудников
   - ApproveSalary(id)
   - MarkAsPaid(id)
   - GetMonthlySalaryReport(month) - итоги за месяц
   - GetSalary()
   - GetSalaries()
   - UpdateSalary()
   - DeleteSalary()

4. backend-salary-handler.go
   - RegisterRoutes() для chi
   - CreateSalary handler
   - GetSalaries handler
   - GetSalary handler
   - UpdateSalary handler
   - DeleteSalary handler
   - CalculateMonthlySalaries handler (POST /calculate)
   - ApproveSalary handler (PATCH /{id}/approve)
   - MarkAsPaid handler (PATCH /{id}/pay)
   - GetMonthlySalaryReport handler (GET /report)

FRONTEND FILES:
1. frontend-vite-salary-types.ts
   - SalaryStatus enum
   - Salary interface
   - CreateSalaryRequest interface
   - SalaryResponse interface
   - SalaryFilter interface
   - MonthlySalaryReport interface

2. frontend-vite-salary-api.ts
   - SalariesApiClient class
   - createSalary()
   - getSalaries()
   - getSalary(id)
   - updateSalary(id, data)
   - deleteSalary(id)
   - calculateMonthlySalaries(month)  // POST /calculate
   - approveSalary(id)
   - markAsPaid(id)
   - getMonthlySalaryReport(month)

3. frontend-vite-SalaryForm.tsx
   - React форма для создания/редактирования
   - Поля: employeeId (select), month (date), baseSalary, clientPayments, deductions
   - Auto-calculation: bonus и total отображаются как read-only
   - Submit, Cancel buttons

4. frontend-vite-SalariesPage.tsx
   - Table view: employee, month, baseSalary, clientPayments, bonus, total, status, actions
   - Buttons: + Add, Edit, Delete, Approve, Pay
   - Filter: по месяцу, по статусу, по сотруднику
   - Bottom: "Calculate All" кнопка для месяца
   - Status badges: draft (gray), approved (yellow), paid (green)

DATABASE:
- migration-create-salaries-table.sql
- Таблица: id, user_id, employee_id, month, base_salary, client_payments, bonus, deductions, total_salary, status, created_at, updated_at
- FOREIGN KEY: employee_id → employees(id)
- Индексы: user_id, employee_id, month, status
- UNIQUE constraint: (user_id, employee_id, month) - только одна зарплата в месяц
- Триггер для updated_at

ТРЕБОВАНИЯ:
- Следуй паттерну Client модуля 100%
- Auto-calculate bonus (10% от ClientPayments)
- Auto-calculate total (Base + Bonus - Deductions)
- Обработка ошибок
- TypeScript everywhere
- Context в методах
- JWT авторизация
- user_id изоляция
- Комментарии на английском

Создай 8 файлов (4 backend + 4 frontend) + 1 SQL миграция.
```

---

## 🎯 Как использовать этот template

### Для Employees:

1. **Скопируйте весь текст из секции "Template Prompt for Employees Module"**
2. **Откройте Claude Chat или Claude Code**
3. **Вставьте prompt полностью**
4. **Отправьте**
5. **Получите 9 файлов (4 backend + 4 frontend + 1 DB)**

### Для Salaries:

1. **Скопируйте весь текст из секции "Template Prompt for Salaries Module"**
2. **Вставьте в Claude**
3. **Отправьте**
4. **Получите 9 файлов**

---

## 📋 Template для любого модуля

Используйте эту структуру для создания prompt для ЛЮБОГО модуля:

```
Создай полный production-ready модуль [NAME] для ZagranEasyFinance.

TECH STACK:
- Backend: Go с chi router, PostgreSQL
- Frontend: Vite + React + TypeScript, Tailwind CSS
- Архитектура: model → repository → service → handler (как Client модуль)

МОДУЛЬ: [NAME] ([DESCRIPTION])

СТРУКТУРА ДАННЫХ:
[Go struct с полями]

API ENDPOINTS:
[Список всех endpoints]

BACKEND FILES:
1. backend-[name]-model.go
2. backend-[name]-repository.go
3. backend-[name]-service.go
4. backend-[name]-handler.go

FRONTEND FILES:
1. frontend-vite-[name]-types.ts
2. frontend-vite-[name]-api.ts
3. frontend-vite-[Name]Form.tsx
4. frontend-vite-[Name]Page.tsx

DATABASE:
[Описание таблицы, индексов, constraints]

ТРЕБОВАНИЯ:
- Следуй паттерну Client модуля 100%
- [Специфичные требования]
- Обработка ошибок на backend и frontend
- TypeScript на frontend (no any)
- Комментарии на английском
- CORS
- JWT авторизация
- user_id изоляция

Создай все файлы.
```

---

## 🔄 Для Contracts модуля

```
Создай полный production-ready модуль CONTRACTS для ZagranEasyFinance.

TECH STACK:
- Backend: Go с chi router, PostgreSQL
- Frontend: Vite + React + TypeScript, Tailwind CSS

МОДУЛЬ: Contracts (Договоры - управление файлами договоров с клиентами)

СТРУКТУРА ДАННЫХ:
```go
type Contract struct {
    ID        int       `db:"id" json:"id"`
    UserID    int       `db:"user_id" json:"user_id"`
    ClientID  int       `db:"client_id" json:"client_id"`      // FOREIGN KEY к clients
    FilePath  string    `db:"file_path" json:"file_path"`
    FileName  string    `db:"file_name" json:"file_name"`
    FileSize  int       `db:"file_size" json:"file_size"`
    MimeType  string    `db:"mime_type" json:"mime_type"`      // "application/pdf"
    CreatedAt time.Time `db:"created_at" json:"created_at"`
    UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
```

API ENDPOINTS:
- GET    /api/contracts           (list с фильтром по clientId)
- POST   /api/contracts           (create - только metadata без файла)
- GET    /api/contracts/{id}      (get single)
- PATCH  /api/contracts/{id}      (update metadata)
- DELETE /api/contracts/{id}      (delete contract + файл)
- POST   /api/contracts/{id}/file      (upload/replace файл)
- GET    /api/contracts/{id}/download  (download файл)

BACKEND FILES:
1. backend-contract-model.go
2. backend-contract-repository.go
3. backend-contract-service.go
4. backend-contract-handler.go

FRONTEND FILES:
1. frontend-vite-contract-types.ts
2. frontend-vite-contract-api.ts
3. frontend-vite-ContractForm.tsx
4. frontend-vite-ContractsPage.tsx

DATABASE:
- migration-create-contracts-table.sql
- FOREIGN KEY на clients(id)

ТРЕБОВАНИЯ:
- File upload обработка (сохранение на disk или S3)
- File download обработка
- Поддержка PDF, DOC, DOCX
- Validation file size (макс 10MB)
- Multipart form data для upload
- CORS для file endpoints

Создай все файлы.
```

---

## ✅ Полный workflow

1. **Clients** ✅ (уже готово)
2. **Employees** - используйте "Template Prompt for Employees"
3. **Salaries** - используйте "Template Prompt for Salaries"
4. **Contracts** - используйте "Template для Contracts"
5. **Expenses refinement** - аналогично

---

## 💡 Tips

- Копируйте **весь** текст prompt до конца
- Замените `[NAME]` на название модуля
- Замените структуры данных на свои поля
- Добавьте специфичные требования
- Не забывайте про миграцию БД
- Всегда проверяйте что prompt включает все 9 файлов

---

**Версия**: 1.0  
**Дата**: 2026-09-03  
**Готово для использования**: ✅