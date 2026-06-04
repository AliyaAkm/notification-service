package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	notificationhandler "notification-service/internal/http/handlers/notification"
	"notification-service/internal/http/middleware"
	"notification-service/internal/http/router"
	notificationrepo "notification-service/internal/repo/postgres/notification"
	templateservice "notification-service/internal/service/template"
	notificationusecase "notification-service/internal/usecase/notification"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")

	cfg, err := ReadEnv()
	if err != nil {
		log.Fatal("configuration error:", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := NewPool(ctx, cfg.DB)
	if err != nil {
		log.Fatal("error connecting to the database pool:", err)
	}
	defer pool.Close()

	repo := notificationrepo.NewRepo(pool)
	renderer := templateservice.NewRenderer()
	useCase := notificationusecase.New(repo, renderer)
	handler := notificationhandler.NewHandler(useCase)
	jwtMgr := middleware.New(
		[]byte(cfg.JWT.Secret),
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		cfg.JWT.AccessTTL,
	)

	engine := router.New(
		handler,
		jwtMgr,
		cfg.InternalAPIKey,
		[]gin.HandlerFunc{
			gin.Logger(),
			gin.Recovery(),
		},
	)

	srv := &http.Server{
		Addr:              cfg.ListenAddr(),
		Handler:           engine,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
	}

	go func() {
		log.Println("notification-service started on", cfg.ListenAddr())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Println("server error:", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown error:", err)
	}

	log.Println("notification-service stopped")
}
