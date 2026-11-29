package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Asmodeus8/oja/server/internal/auth"
	"github.com/Asmodeus8/oja/server/internal/books"
	"github.com/Asmodeus8/oja/server/internal/config"
	"github.com/Asmodeus8/oja/server/internal/crm"
	"github.com/Asmodeus8/oja/server/internal/desk"
	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/org"
	"github.com/Asmodeus8/oja/server/internal/people"
	"github.com/Asmodeus8/oja/server/internal/projects"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Bootstrap(ctx context.Context, tx pgx.Tx, orgID string) error {
	if err := crm.Bootstrap(ctx, tx, orgID); err != nil {
		return err
	}
	if err := books.Bootstrap(ctx, tx, orgID); err != nil {
		return err
	}
	return desk.Bootstrap(ctx, tx, orgID)
}

func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status(), "ms", time.Since(start).Milliseconds())
	})
}

func Router(cfg config.Config, pool *pgxpool.Pool) http.Handler {
	return router(cfg, pool, false)
}

func router(cfg config.Config, pool *pgxpool.Pool, syncReset bool) http.Handler {
	authSvc := &auth.Service{Pool: pool, CookieSecure: cfg.CookieSecure, AllowSignup: cfg.AllowSignup, Bootstrap: Bootstrap}
	orgSvc := &org.Service{Pool: pool}
	crmSvc := &crm.Service{Pool: pool}
	booksSvc := &books.Service{Pool: pool}
	projectSvc := &projects.Service{Pool: pool}
	deskSvc := &desk.Service{Pool: pool}
	peopleSvc := &people.Service{Pool: pool}
	h := httpx.H

	r := chi.NewRouter()
	var root http.Handler = r
	r.Use(middleware.RequestID, middleware.RealIP, requestLog, middleware.Recoverer, middleware.Timeout(30*time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/signup", h(authSvc.Signup))
		r.Post("/auth/login", h(authSvc.Login))
		r.Post("/auth/logout", h(authSvc.Logout))
		if cfg.DemoMode && cfg.ResetToken != "" {
			r.Method(http.MethodPost, "/demo/reset", &demoReset{pool: pool, token: cfg.ResetToken, handler: func() http.Handler { return root }, wait: syncReset})
		}
		r.Get("/config", func(w http.ResponseWriter, _ *http.Request) {
			httpx.JSON(w, 200, map[string]any{"allow_signup": cfg.AllowSignup, "demo": cfg.DemoMode})
		})

		r.Group(func(r chi.Router) {
			r.Use(authSvc.Require)
			r.Get("/me", h(authSvc.Me))

			r.Route("/orgs/{orgID}", func(r chi.Router) {
				r.Use(orgSvc.Scope)
				admin := org.RequireRole(org.Admin)

				r.Get("/", h(orgSvc.Get))
				r.With(admin).Patch("/", h(orgSvc.Update))
				r.Get("/members", h(orgSvc.Members))
				r.With(admin).Post("/members", h(orgSvc.AddMember))
				r.With(admin).Patch("/members/{userID}", h(orgSvc.UpdateMember))
				r.With(admin).Delete("/members/{userID}", h(orgSvc.RemoveMember))
				r.With(admin).Get("/audit", h(orgSvc.Audit))

				r.Route("/crm", func(r chi.Router) {
					r.Get("/summary", h(crmSvc.Summary))
					r.Get("/companies", h(crmSvc.ListCompanies))
					r.Post("/companies", h(crmSvc.CreateCompany))
					r.Get("/companies/{id}", h(crmSvc.GetCompany))
					r.Patch("/companies/{id}", h(crmSvc.UpdateCompany))
					r.Delete("/companies/{id}", h(crmSvc.DeleteCompany))
					r.Get("/contacts", h(crmSvc.ListContacts))
					r.Post("/contacts", h(crmSvc.CreateContact))
					r.Get("/contacts/{id}", h(crmSvc.GetContact))
					r.Patch("/contacts/{id}", h(crmSvc.UpdateContact))
					r.Delete("/contacts/{id}", h(crmSvc.DeleteContact))
					r.Get("/stages", h(crmSvc.ListStages))
					r.With(admin).Post("/stages", h(crmSvc.CreateStage))
					r.With(admin).Patch("/stages/{id}", h(crmSvc.UpdateStage))
					r.With(admin).Delete("/stages/{id}", h(crmSvc.DeleteStage))
					r.Get("/deals", h(crmSvc.ListDeals))
					r.Post("/deals", h(crmSvc.CreateDeal))
					r.Get("/deals/{id}", h(crmSvc.GetDeal))
					r.Patch("/deals/{id}", h(crmSvc.UpdateDeal))
					r.Delete("/deals/{id}", h(crmSvc.DeleteDeal))
					r.Get("/activities", h(crmSvc.ListActivities))
					r.Post("/activities", h(crmSvc.CreateActivity))
					r.Patch("/activities/{id}", h(crmSvc.UpdateActivity))
					r.Delete("/activities/{id}", h(crmSvc.DeleteActivity))
				})

				r.Route("/books", func(r chi.Router) {
					r.Get("/summary", h(booksSvc.Summary))
					r.Get("/items", h(booksSvc.ListItems))
					r.Post("/items", h(booksSvc.CreateItem))
					r.Patch("/items/{id}", h(booksSvc.UpdateItem))
					r.Get("/accounts", h(booksSvc.ListAccounts))
					r.With(admin).Post("/accounts", h(booksSvc.CreateAccount))
					r.Get("/journal", h(booksSvc.Journal))
					r.Get("/reports/profit-and-loss", h(booksSvc.ProfitAndLoss))
					r.Get("/reports/balance-sheet", h(booksSvc.BalanceSheet))
					r.Get("/reports/aging", h(booksSvc.Aging))
					r.Get("/expenses", h(booksSvc.ListExpenses))
					r.Post("/expenses", h(booksSvc.CreateExpense))
					r.Delete("/expenses/{id}", h(booksSvc.DeleteExpense))
					r.Get("/{kind}", h(booksSvc.ListDocuments))
					r.Post("/{kind}", h(booksSvc.CreateDocument))
					r.Get("/{kind}/{id}", h(booksSvc.GetDocument))
					r.Patch("/{kind}/{id}", h(booksSvc.UpdateDocument))
					r.Delete("/{kind}/{id}", h(booksSvc.DeleteDocument))
					r.Post("/{kind}/{id}/convert", h(booksSvc.ConvertQuote))
					r.Post("/{kind}/{id}/payments", h(booksSvc.RecordPayment))
					r.Delete("/{kind}/{id}/payments/{paymentID}", h(booksSvc.DeletePayment))
					r.Post("/{kind}/{id}/{action}", h(booksSvc.Transition))
				})

				r.Route("/projects", func(r chi.Router) {
					r.Get("/summary", h(projectSvc.Summary))
					r.Get("/tasks", h(projectSvc.ListTasks))
					r.Post("/tasks", h(projectSvc.CreateTask))
					r.Get("/tasks/{id}", h(projectSvc.GetTask))
					r.Patch("/tasks/{id}", h(projectSvc.UpdateTask))
					r.Delete("/tasks/{id}", h(projectSvc.DeleteTask))
					r.Get("/tasks/{id}/comments", h(projectSvc.Comments))
					r.Post("/tasks/{id}/comments", h(projectSvc.AddComment))
					r.Get("/time", h(projectSvc.ListTime))
					r.Post("/time", h(projectSvc.LogTime))
					r.Delete("/time/{id}", h(projectSvc.DeleteTime))
					r.Get("/", h(projectSvc.List))
					r.Post("/", h(projectSvc.Create))
					r.Get("/{id}", h(projectSvc.Get))
					r.Patch("/{id}", h(projectSvc.Update))
					r.With(admin).Delete("/{id}", h(projectSvc.Delete))
				})

				r.Route("/desk", func(r chi.Router) {
					r.Get("/summary", h(deskSvc.Summary))
					r.Get("/sla", h(deskSvc.ListSLA))
					r.With(admin).Put("/sla", h(deskSvc.UpdateSLA))
					r.Get("/tickets", h(deskSvc.List))
					r.Post("/tickets", h(deskSvc.Create))
					r.Get("/tickets/{id}", h(deskSvc.Get))
					r.Patch("/tickets/{id}", h(deskSvc.Update))
					r.Post("/tickets/{id}/messages", h(deskSvc.AddMessage))
				})

				r.Route("/people", func(r chi.Router) {
					r.Get("/summary", h(peopleSvc.Summary))
					r.Get("/me", h(peopleSvc.Me))
					r.Get("/departments", h(peopleSvc.Departments))
					r.Get("/employees", h(peopleSvc.List))
					r.With(admin).Post("/employees", h(peopleSvc.Create))
					r.Get("/employees/{id}", h(peopleSvc.Get))
					r.With(admin).Patch("/employees/{id}", h(peopleSvc.Update))
					r.Get("/leave", h(peopleSvc.ListLeave))
					r.Post("/leave", h(peopleSvc.RequestLeave))
					r.Get("/leave/balances", h(peopleSvc.Balances))
					r.Post("/leave/{id}/{action}", h(peopleSvc.DecideLeave))
					r.With(admin).Get("/attendance", h(peopleSvc.Attendance))
					r.Get("/attendance/today", h(peopleSvc.MyDay))
					r.Post("/attendance/{action}", h(peopleSvc.Clock))
				})
			})
		})
	})
	return r
}
