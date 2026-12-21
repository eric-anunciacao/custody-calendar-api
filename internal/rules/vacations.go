package rules

import (
	"context"
	"fmt"
	"time"

	"custody-calendar-api/internal/domain"
)

// VacationRule registra os blocos de férias configurados. Feriados
// dentro das férias são ignorados; aniversários sobrepõem apenas o dia
// (o bloco é quebrado ao redor deles e a BirthdayRule emite o dia).
type VacationRule struct{}

func (VacationRule) Name() string { return "ferias" }

func (VacationRule) Apply(ctx context.Context, b *Builder) error {
	const vacationNotes = "Feriados nas férias ignorados; aniversários sobrepõem apenas o dia"

	for _, period := range b.Config.Vacations {
		halves, ok := b.VacationHalves(period.Month)
		if !ok {
			continue
		}
		lastDay := time.Date(b.Year, period.Month+1, 0, 0, 0, 0, 0, b.Location).Day()
		monthName := monthNamePT(period.Month)

		appendVacationBlock(b,
			b.Date(period.Month, 1),
			b.Date(period.Month, period.SplitDay),
			halves[0],
			fmt.Sprintf("Férias de %s (%02d a %02d)", monthName, 1, period.SplitDay),
			vacationNotes,
		)
		appendVacationBlock(b,
			b.Date(period.Month, period.SplitDay+1),
			b.Date(period.Month, lastDay),
			halves[1],
			fmt.Sprintf("Férias de %s (%02d a %02d)", monthName, period.SplitDay+1, lastDay),
			vacationNotes,
		)
	}
	return nil
}

// appendVacationBlock emite o bloco de férias quebrado em segmentos
// contíguos ao redor dos dias de aniversário.
func appendVacationBlock(b *Builder, start, end time.Time, assigned domain.Parent, title, notes string) {
	hasBirthdayOn := make(map[string]bool)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if len(b.BirthdaysOn(d)) > 0 {
			hasBirthdayOn[DateKey(d)] = true
		}
	}

	var segStart, segPrev time.Time
	flushSegment := func() {
		if segStart.IsZero() {
			return
		}
		b.Add(domain.CalendarEvent{
			StartDate: segStart,
			EndDate:   segPrev,
			Type:      domain.EventTypeVacationBlock,
			Title:     title,
			Assigned:  assigned,
			Notes:     notes,
		})
		segStart = time.Time{}
		segPrev = time.Time{}
	}

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if hasBirthdayOn[DateKey(d)] {
			flushSegment()
			continue
		}
		if segStart.IsZero() {
			segStart = d
		}
		segPrev = d
	}
	flushSegment()
}
