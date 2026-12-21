package rules

import (
	"context"

	"custody-calendar-api/internal/domain"
)

// ChristmasRule registra o período do Natal (por padrão, 24 a 26/12),
// que sobrepõe todas as outras regras. O responsável segue a paridade
// do ano: anos pares com a Mãe, anos ímpares com o Pai.
type ChristmasRule struct{}

func (ChristmasRule) Name() string { return "natal" }

func (ChristmasRule) Apply(ctx context.Context, b *Builder) error {
	b.Add(domain.CalendarEvent{
		StartDate:  b.Date(12, b.Config.ChristmasStartDay),
		EndDate:    b.Date(12, b.Config.ChristmasEndDay),
		Type:       domain.EventTypeHoliday,
		Title:      "Natal",
		Assigned:   domain.ParentForEvenOddYear(b.Year),
		Notes:      "Sobrepõe todas as demais regras no período",
		IsOverride: true,
	})
	return nil
}
