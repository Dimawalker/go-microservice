package main

import (
    "context"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gorilla/mux"

    "go-microservice/handlers"
    "go-microservice/metrics"
    "go-microservice/services"
    "go-microservice/utils"
)

func main() {
    slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

    userSvc := services.NewUserService()
    audit := utils.NewAuditLog(4, 10000) // 4 воркера, буфер 10k

    integrationSvc, err := services.NewIntegrationService()
    if err != nil {
        slog.Error("minio init failed", "err", err)
        // не фаталим: сервис может работать без S3
    }

    uh := handlers.NewUserHandler(userSvc, audit)
    ih := handlers.NewIntegrationHandler(integrationSvc)

    r := mux.NewRouter()

    // /metrics — БЕЗ middleware, чтобы не было рекурсии
    r.Handle("/metrics", metrics.Handler())

    api := r.PathPrefix("/api").Subrouter()
    api.Use(utils.LoggingMiddleware)
    api.Use(metrics.MetricsMiddleware)
    api.Use(utils.RateLimitMiddleware)

    api.HandleFunc("/users", uh.List).Methods(http.MethodGet)
    api.HandleFunc("/users", uh.Create).Methods(http.MethodPost)
    api.HandleFunc("/users/{id:[0-9]+}", uh.Get).Methods(http.MethodGet)
    api.HandleFunc("/users/{id:[0-9]+}", uh.Update).Methods(http.MethodPut)
    api.HandleFunc("/users/{id:[0-9]+}", uh.Delete).Methods(http.MethodDelete)

    if integrationSvc != nil {
        api.HandleFunc("/files", ih.Upload).Methods(http.MethodPost)
        api.HandleFunc("/files", ih.Download).Methods(http.MethodGet)
    }

    srv := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    go func() {
        slog.Info("starting server", "addr", srv.Addr)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            slog.Error("server error", "err", err)
            os.Exit(1)
        }
    }()

    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    _ = srv.Shutdown(ctx)
    slog.Info("shutdown complete")
}