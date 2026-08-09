package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "suzuki-sales/backend/docs"

	authApp "suzuki-sales/backend/internal/auth/application"
	authHandler "suzuki-sales/backend/internal/auth/handler"
	authRepo "suzuki-sales/backend/internal/auth/repository"

	carApp "suzuki-sales/backend/internal/car/application"
	carHandler "suzuki-sales/backend/internal/car/handler"
	carRepo "suzuki-sales/backend/internal/car/repository"

	variantApp "suzuki-sales/backend/internal/variant/application"
	variantHandler "suzuki-sales/backend/internal/variant/handler"
	variantRepo "suzuki-sales/backend/internal/variant/repository"

	stockApp "suzuki-sales/backend/internal/stock/application"
	stockHandler "suzuki-sales/backend/internal/stock/handler"
	stockRepo "suzuki-sales/backend/internal/stock/repository"

	promoApp "suzuki-sales/backend/internal/promo/application"
	promoHandler "suzuki-sales/backend/internal/promo/handler"
	promoRepo "suzuki-sales/backend/internal/promo/repository"

	voucherApp "suzuki-sales/backend/internal/voucher/application"
	voucherHandler "suzuki-sales/backend/internal/voucher/handler"
	voucherRepo "suzuki-sales/backend/internal/voucher/repository"

	leadApp "suzuki-sales/backend/internal/lead/application"
	leadHandler "suzuki-sales/backend/internal/lead/handler"
	leadRepo "suzuki-sales/backend/internal/lead/repository"

	simApp "suzuki-sales/backend/internal/simulation/application"
	simHandler "suzuki-sales/backend/internal/simulation/handler"
	simRepo "suzuki-sales/backend/internal/simulation/repository"

	"suzuki-sales/backend/internal/platform/config"
	"suzuki-sales/backend/internal/platform/db"
	"suzuki-sales/backend/internal/platform/httpapi"
	"suzuki-sales/backend/internal/platform/logger"
)

// @title          Suzuki Sales Platform API
// @version        1.0
// @description    API untuk website penjualan mobil Suzuki.
// @BasePath       /api/v1
// @securityDefinitions.apikey bearerAuth
// @in              header
// @name            Authorization

func main() {
	cfg := config.Load()
	log := logger.New(cfg.Env)
	logger.WithLogger(context.Background(), log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if pool == nil {
		log.Warn("DATABASE_URL kosong — jalankan tanpa database (hanya endpoint /health /ready /swagger)")
	}

	jwt := httpapi.NewJWTService(cfg.JWTSecret, time.Duration(cfg.TokenTTL)*time.Second, time.Duration(cfg.RefreshTTL)*time.Second)

	// repos (nil-safe: pool nil → feature route tetap terpasang, request gagal 500)
	var poolPtr *pgxpool.Pool
	if pool != nil {
		poolPtr = pool.Pool
	}
	authRepoImpl := authRepo.New(poolPtr)
	carRepoImpl := carRepo.New(poolPtr)
	variantRepoImpl := variantRepo.NewVariant(poolPtr)
	stockRepoImpl := stockRepo.NewStock(poolPtr)
	promoRepoImpl := promoRepo.New(poolPtr)
	voucherRepoImpl := voucherRepo.New(poolPtr)
	leadRepoImpl := leadRepo.New(poolPtr)
	simRepoImpl := simRepo.New(poolPtr)

	// services
	authSvc := authApp.New(authRepoImpl, jwt)
	carSvc := carApp.New(carRepoImpl)
	variantSvc := variantApp.NewVariant(variantRepoImpl)
	stockSvc := stockApp.NewStock(stockRepoImpl)
	promoSvc := promoApp.New(promoRepoImpl)
	voucherSvc := voucherApp.New(voucherRepoImpl)
	leadSvc := leadApp.New(leadRepoImpl)
	simSvc := simApp.New(simRepoImpl)

	// handlers
	authH := authHandler.New(authSvc)
	carH := carHandler.New(carSvc)
	variantH := variantHandler.New(variantSvc)
	stockH := stockHandler.New(stockSvc)
	promoH := promoHandler.New(promoSvc)
	voucherH := voucherHandler.New(voucherSvc)
	leadH := leadHandler.New(leadSvc)
	simH := simHandler.New(simSvc, cfg.InterestRate)

	// router
	r := chi.NewRouter()
	r.Use(httpapi.RequestID)
	r.Use(httpapi.Recover)
	r.Use(httpapi.Logging)
	r.Use(httpapi.CORS([]string{"*"}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/ready", func(w http.ResponseWriter, _ *http.Request) {
		if pool == nil {
			http.Error(w, "database not configured", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	r.Route("/api/v1", func(api chi.Router) {
		authH.Routes(api)

		// sales (Bearer + role SALES/ADMIN)
		sales := chi.NewRouter()
		sales.Use(jwt.Auth)
		sales.Use(httpapi.RequireRole("SALES", "ADMIN"))

		// admin (Bearer + role ADMIN)
		admin := chi.NewRouter()
		admin.Use(jwt.Auth)
		admin.Use(httpapi.RequireRole("ADMIN"))

		carH.Routes(api, admin)
		promoH.Routes(api, admin)
		leadH.Routes(api, sales, admin)
		simH.Routes(api)
		variantH.Routes(admin)
		stockH.Routes(admin)
		voucherH.Routes(admin)

		api.Mount("/", sales)
		api.Mount("/", admin)
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("api started", slog.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", slog.String("error", err.Error()))
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	if pool != nil {
		pool.Close()
	}
}
