package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"custody-calendar-api/internal/interfaceadapter/exporter"
	adapterhttp "custody-calendar-api/internal/interfaceadapter/http"
	"custody-calendar-api/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		logger.Warn("falha ao carregar fuso America/Sao_Paulo, usando UTC", "error", err)
		loc = time.UTC
	}

	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	excelExporter := exporter.NewExcelizeExporter()
	scheduleUC := usecase.NewGenerateScheduleUseCase(excelExporter)
	scheduleHandler := adapterhttp.NewScheduleHandler(scheduleUC, loc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/custody-schedules/spreadsheet", scheduleHandler.Generate)

	srv := &http.Server{
		Addr:         addr,
		Handler:      loggingMiddleware(logger, mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("servidor HTTP iniciado", "addr", addr, "timezone", loc.String())
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error("erro fatal no servidor HTTP", "error", serveErr)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("encerrando servidor HTTP...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("erro ao desligar servidor graciosamente", "error", err)
	}
	logger.Info("servidor encerrado")
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("requisicao concluida",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
