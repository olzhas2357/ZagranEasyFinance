package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	// "/FinSight/internal/client"

	"github.com/Dominic-Talgatto/go-project/internal/client"
	"github.com/Dominic-Talgatto/go-project/internal/dashboard"
	appdb "github.com/Dominic-Talgatto/go-project/internal/db"
	"github.com/Dominic-Talgatto/go-project/internal/document"
	"github.com/Dominic-Talgatto/go-project/internal/employee"
	"github.com/Dominic-Talgatto/go-project/internal/kpi"
	"github.com/Dominic-Talgatto/go-project/internal/manager"
	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/Dominic-Talgatto/go-project/internal/monthclosure"
	"github.com/Dominic-Talgatto/go-project/internal/payment"
	"github.com/Dominic-Talgatto/go-project/internal/plan"
	"github.com/Dominic-Talgatto/go-project/internal/salary"
	"github.com/Dominic-Talgatto/go-project/internal/timesheet"
	"github.com/Dominic-Talgatto/go-project/internal/transaction"
	"github.com/Dominic-Talgatto/go-project/internal/user"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// loadDotEnv populates process environment variables from a .env file if present,
// without overriding variables already set in the shell. This keeps JWT_SECRET (and
// other config) stable across restarts of `go run ./cmd/main.go` in a fresh terminal,
// where an unset JWT_SECRET would otherwise silently fall back to a default and
// invalidate every previously issued token.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if _, alreadySet := os.LookupEnv(key); !alreadySet {
			os.Setenv(key, value)
		}
	}
}

func main() {
	loadDotEnv(".env")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://olzhas:2357@localhost:5432/mydb?sslmode=disable"
	}

	db := appdb.NewPool(dbURL)
	defer db.Close()
	if err := appdb.EnsurePlanControlSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize plan-control schema: %v", err)
	}
	if err := appdb.EnsureAccessControlSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize access-control schema: %v", err)
	}
	if err := appdb.EnsureCurrencySchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize currency schema: %v", err)
	}
	if err := appdb.EnsureTransactionClientSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize client-payment schema: %v", err)
	}
	if err := appdb.EnsureClientReceiptSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize client receipt schema: %v", err)
	}
	if err := appdb.EnsurePaymentScheduleSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize payment schedule schema: %v", err)
	}
	if err := appdb.EnsureManagerNotificationSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize manager notification schema: %v", err)
	}
	if err := appdb.EnsureDirectorSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize director schema: %v", err)
	}
	if err := appdb.EnsureWorkforceSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize workforce schema: %v", err)
	}
	if err := appdb.EnsurePayrollSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize payroll schema: %v", err)
	}
	if err := appdb.EnsureManagerPlanSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize manager plan schema: %v", err)
	}
	if err := appdb.EnsureTimesheetSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize timesheet schema: %v", err)
	}
	if err := appdb.EnsureWorkNormSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize work norm schema: %v", err)
	}

	if err := appdb.EnsureKPISchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize kpi schema: %v", err)
	}
	if err := appdb.EnsureDocumentSchema(context.Background(), db); err != nil {
		log.Fatalf("could not initialize document schema: %v", err)
	}

	// Repositories
	userRepo := user.NewRepository(db)
	txRepo := transaction.NewRepository(db)
	dashRepo := dashboard.NewRepository(db)

	// Services
	userService := user.NewService(userRepo)

	// Handlers
	userHandler := user.NewHandler(userService)
	dashHandler := dashboard.NewHandler(dashRepo)

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	clientRepo := client.NewRepository(db)
	clientService := client.NewService(clientRepo, uploadDir)
	clientHandler := client.NewHandler(clientService)
	paymentRepo := payment.NewRepository(db)
	paymentService := payment.NewService(paymentRepo, uploadDir)
	paymentHandler := payment.NewHandler(paymentService)

	managerRepo := manager.NewRepository(db)
	managerService := manager.NewService(managerRepo)
	managerHandler := manager.NewHandler(managerService)
	timesheetHandler := timesheet.NewHandler(db)

	employeeRepo := employee.NewRepository(db)
	employeeService := employee.NewService(employeeRepo)
	employeeHandler := employee.NewHandler(employeeService)

	salaryRepo := salary.NewRepository(db)
	salaryService := salary.NewService(salaryRepo, employeeRepo)
	salaryHandler := salary.NewHandler(salaryService)

	documentRepo := document.NewRepository(db)
	documentService := document.NewService(documentRepo, uploadDir)
	documentHandler := document.NewHandler(documentService, func(ctx context.Context, accountID, loginUserID int) (int, error) {
		m, err := managerService.ResolveByLoginUser(ctx, accountID, loginUserID)
		if err != nil {
			return 0, err
		}
		return m.ID, nil
	})

	planRepo := plan.NewRepository(db)

	monthClosureRepo := monthclosure.NewRepository(db)
	monthClosureService := monthclosure.NewService(monthClosureRepo)
	monthClosureHandler := monthclosure.NewHandler(monthClosureService)
	txService := transaction.NewService(txRepo, monthClosureRepo)
	txHandler := transaction.NewHandler(txService)

	planService := plan.NewService(planRepo, monthClosureRepo)
	planHandler := plan.NewHandler(planService)

	// Transaction module (существует)
	// transactionRepo := transaction.NewRepository(db)
	// transactionService := transaction.NewService(transactionRepo)
	// transactionHandler := transaction.NewHandler(transactionService)

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	origins := strings.Split(os.Getenv("CORS_ORIGINS"), ",")
	if len(origins) == 1 && origins[0] == "" {
		origins = []string{"http://localhost:5173", "http://localhost:3000"}
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Public routes
	r.Post("/api/auth/login", userHandler.Login)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	auth := middleware.AuthWithDB(db)

	// r.Route("/api/transactions", func(r chi.Router) {
	// 	r.Use(middleware.Auth)
	// 	transactionHandler.RegisterRoutes(r)
	// })

	// Регистрация routes
	r.Route("/api/clients", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("clients"))
		clientHandler.RegisterRoutes(r)
	})
	r.Route("/api/payments", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("clients"))
		paymentHandler.RegisterRoutes(r)
	})

	r.Route("/api/managers", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("managers"))
		managerHandler.RegisterRoutes(r)
	})

	r.Route("/api/employees", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("employees"))
		employeeHandler.RegisterRoutes(r)
	})
	r.Route("/api/timesheets", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("timesheets"))
		timesheetHandler.RegisterRoutes(r)
	})

	r.Route("/api/salaries", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("salaries"))
		salaryHandler.RegisterRoutes(r)
	})

	kpiHandler := kpi.NewHandler(kpi.NewRepository(db))
	r.Route("/api/kpi", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("kpi"))
		kpiHandler.RegisterDirectorRoutes(r)
	})
	r.Route("/api/my", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("my_work"))
		kpiHandler.RegisterMyRoutes(r)
	})

	r.Route("/api/plans", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("plans"))
		planHandler.RegisterRoutes(r)
	})

	r.Route("/api/documents", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("documents"))
		documentHandler.RegisterRoutes(r)
	})

	r.Route("/api/month-closures", func(r chi.Router) {
		r.Use(auth)
		r.Use(middleware.RequireResource("month_closures"))
		monthClosureHandler.RegisterRoutes(r)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(auth)

		r.Get("/api/me", userHandler.Me)
		r.With(middleware.RequireTeamAdmin).Get("/api/users", userHandler.List)
		r.With(middleware.RequireTeamAdmin).Post("/api/users", userHandler.Create)
		r.With(middleware.RequireTeamAdmin).Patch("/api/users/{id}", userHandler.Update)
		r.With(middleware.RequireTeamAdmin).Patch("/api/company", userHandler.UpdateCompany)

		// Transactions
		r.With(middleware.RequireResource("transactions")).Post("/api/transactions", txHandler.Create)
		r.With(middleware.RequireResource("transactions")).Get("/api/transactions", txHandler.List)
		r.With(middleware.RequireResource("transactions")).Get("/api/transactions/{id}", txHandler.GetByID)
		r.With(middleware.RequireResource("transactions")).Patch("/api/transactions/{id}", txHandler.Update)
		r.With(middleware.RequireResource("transactions")).Delete("/api/transactions/{id}", txHandler.Delete)

		// Dashboard
		r.With(middleware.RequireResource("dashboard")).Get("/api/dashboard/summary", dashHandler.Summary)
		r.With(middleware.RequireResource("dashboard")).Get("/api/dashboard/breakdown", dashHandler.Breakdown)
		r.With(middleware.RequireResource("dashboard")).Get("/api/dashboard/cashflow", dashHandler.CashFlow)
		r.With(middleware.RequireResource("dashboard")).Get("/api/dashboard/sales-performance", dashHandler.SalesPerformance)

	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("FinSight API running on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
