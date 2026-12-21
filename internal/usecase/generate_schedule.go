package usecase

import (
	"context"
	"fmt"
	"time"

	"custody-calendar-api/internal/domain"
	"custody-calendar-api/internal/rules"
)

type ScheduleExporter interface {
	Export(ctx context.Context, year int, events []domain.CalendarEvent) ([]byte, error)
}

type ExportFormat string

const (
	ExportFormatXLSX ExportFormat = "xlsx"
	ExportFormatHTML ExportFormat = "html"
)

type GenerateScheduleInput struct {
	Year               int
	Holidays           []domain.Holiday
	Birthdays          []domain.Birthday
	Location           *time.Location
	FirstWeekendParent domain.Parent
	FirstHolidayParent domain.Parent
	MothersDayDate     time.Time
	FathersDayDate     time.Time
	ReveillonParent    domain.Parent
	ExportFormat       ExportFormat
}

type GenerateScheduleUseCase struct {
	exporters map[ExportFormat]ScheduleExporter
	rules     []rules.Rule
	config    rules.Config
}

// Option ajusta o comportamento do caso de uso na construção.
type Option func(*GenerateScheduleUseCase)

// WithRules substitui o conjunto de regras de convivência. A ordem da
// lista define a precedência entre as regras. Sem esta opção, valem as
// regras do acordo atual (rules.DefaultRules).
func WithRules(list ...rules.Rule) Option {
	return func(uc *GenerateScheduleUseCase) {
		uc.rules = list
	}
}

// WithRuleConfig substitui os parâmetros das regras padrão (meses de
// férias, janela do Natal, início do fim de semana).
func WithRuleConfig(cfg rules.Config) Option {
	return func(uc *GenerateScheduleUseCase) {
		uc.config = cfg
	}
}

func NewGenerateScheduleUseCase(exporters map[ExportFormat]ScheduleExporter, opts ...Option) *GenerateScheduleUseCase {
	cloned := make(map[ExportFormat]ScheduleExporter, len(exporters))
	for k, v := range exporters {
		if v != nil {
			cloned[k] = v
		}
	}

	uc := &GenerateScheduleUseCase{
		exporters: cloned,
		rules:     rules.DefaultRules(),
		config:    rules.DefaultConfig(),
	}
	for _, opt := range opts {
		opt(uc)
	}
	return uc
}

// Execute monta o Builder com os dados de entrada, executa as regras de
// convivência na ordem de precedência e exporta o cronograma resultante.
// As regras em si vivem no pacote rules; este método é apenas o
// orquestrador.
func (uc *GenerateScheduleUseCase) Execute(ctx context.Context, input GenerateScheduleInput) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	builder, err := rules.NewBuilder(rules.Params{
		Year:               input.Year,
		Location:           input.Location,
		Holidays:           input.Holidays,
		Birthdays:          input.Birthdays,
		FirstWeekendParent: input.FirstWeekendParent,
		FirstHolidayParent: input.FirstHolidayParent,
		ReveillonParent:    input.ReveillonParent,
		MothersDayDate:     input.MothersDayDate,
		FathersDayDate:     input.FathersDayDate,
		Config:             uc.config,
	})
	if err != nil {
		return nil, err
	}

	for _, rule := range uc.rules {
		if err := rule.Apply(ctx, builder); err != nil {
			return nil, err
		}
	}

	events := builder.Events()

	format := input.ExportFormat
	if format == "" {
		format = ExportFormatXLSX
	}

	exporter, ok := uc.exporters[format]
	if !ok || exporter == nil {
		return nil, fmt.Errorf("exporter não registrado para o formato %q", format)
	}

	fileBytes, err := exporter.Export(ctx, input.Year, events)
	if err != nil {
		return nil, fmt.Errorf("exportar cronograma: %w", err)
	}

	return fileBytes, nil
}
