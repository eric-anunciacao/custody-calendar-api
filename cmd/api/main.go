package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"custody-calendar-api/internal/infrastructure/server"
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
		logger.Warn("Falha ao carregar fuso America/Sao_Paulo, usando UTC", "error", err)
		loc = time.UTC
	}

	scheduleUC := usecase.NewGenerateScheduleUseCase(map[usecase.ExportFormat]usecase.ScheduleExporter{
		usecase.ExportFormatXLSX: exporter.NewExcelizeExporter(),
		usecase.ExportFormatHTML: exporter.NewHTMLExporter(),
	})
	scheduleHandler := adapterhttp.NewScheduleHandler(scheduleUC, loc)

	httpSrv := server.NewHTTPServer(server.Config{
		Addr: os.Getenv("SERVER_ADDR"),
	}, logger, scheduleHandler)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := httpSrv.Run(ctx); err != nil {
		logger.Error("Servidor encerrado com erro", "error", err)
		os.Exit(1)
	}
}
