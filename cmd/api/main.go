package main

import (
	"context"
	"custody-calendar-api/internal/config"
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

	footerConfig := config.LoadFooterConfig()
	footerInfo := exporter.FooterInfo{
		AuthorName:  footerConfig.AuthorName,
		AuthorURL:   footerConfig.AuthorURL,
		AuthorEmail: footerConfig.AuthorEmail,
		RepoName:    footerConfig.RepoName,
		RepoURL:     footerConfig.RepoURL,
	}

	scheduleUC := usecase.NewGenerateScheduleUseCase(map[usecase.ExportFormat]usecase.ScheduleExporter{
		usecase.ExportFormatXLSX: exporter.NewExcelizeExporter(footerInfo),
		usecase.ExportFormatHTML: exporter.NewHTMLExporter(footerInfo),
	})
	scheduleHandler := adapterhttp.NewScheduleHandlerWithUI(scheduleUC, loc, footerInfo)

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
