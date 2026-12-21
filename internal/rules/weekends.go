package rules

import (
	"context"
	"fmt"
	"time"

	"custody-calendar-api/internal/domain"
)

// WeekendHolidayRule percorre o ano emitindo os fins de semana e os
// feriados fora de férias e do Natal.
//
// Fins de semana e feriados vivem na mesma regra porque interagem: um
// feriado dentro do fim de semana quebra o bloco, assume apenas o dia e
// avança a alternância de feriados; os ajustes de Dia das Mães e Dia dos
// Pais também acontecem dentro do fim de semana.
type WeekendHolidayRule struct{}

func (WeekendHolidayRule) Name() string { return "fins-de-semana-e-feriados" }

func (WeekendHolidayRule) Apply(ctx context.Context, b *Builder) error {
	postVacationSynced := make(map[time.Month]bool)

	start := b.Date(time.January, 1)
	end := b.Date(time.December, 31)

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return err
		}

		// Feriados fora de finais de semana (ignora férias e período de Natal).
		if h, isHoliday := b.HolidayOn(d); isHoliday && !b.IsChristmasPeriod(d) {
			_, _, inVacation := b.VacationParentFor(d)
			if !inVacation && !b.IsWeekendDay(d) {
				hParent := b.HolidayParentFor(d, h.Name)

				hTitle := fmt.Sprintf("Feriado - %s", h.Name)
				if h.Name == "" {
					hTitle = "Feriado"
				}

				b.Add(domain.CalendarEvent{
					StartDate:  d,
					EndDate:    d,
					Type:       domain.EventTypeHoliday,
					Title:      hTitle,
					Assigned:   hParent,
					Notes:      "Feriado fora do final de semana (alternância por feriado)",
					IsOverride: true,
				})
			}
		}

		if d.Weekday() != b.Config.WeekendStart {
			continue
		}

		weekendStart := d
		weekendMid := d.AddDate(0, 0, 1)
		weekendEnd := weekendMid.AddDate(0, 0, 1)
		days := []time.Time{weekendStart, weekendMid, weekendEnd}

		// Nos meses de férias vigora o regime de férias. Fins de semana
		// que cruzam a fronteira das férias (ex.: sexta 30/07 a domingo
		// 01/08) não podem ser simplesmente descartados: o dia de
		// encerramento fora do mês de férias fecha o período com quem
		// ficou na 2ª metade das férias, sem troca extra.
		if b.IsVacationMonth(weekendStart.Month()) || b.IsVacationMonth(weekendEnd.Month()) {
			b.emitVacationClosingDay(weekendStart, weekendEnd)
			b.emitReveillonWeekend(days)
			continue
		}

		// Natal sobrepõe o final de semana quando houver interseção.
		if b.IsChristmasPeriod(weekendStart) || b.IsChristmasPeriod(weekendMid) || b.IsChristmasPeriod(weekendEnd) {
			continue
		}

		// Garante que o primeiro final de semana após cada período de
		// férias seja do outro genitor em relação a quem ficou na 2ª
		// metade das férias.
		for _, period := range b.Config.Vacations {
			if weekendStart.Month() == period.Month+1 && !postVacationSynced[period.Month] {
				if halves, ok := b.VacationHalves(period.Month); ok {
					b.SetWeekendParent(halves[1].Next())
				}
				postVacationSynced[period.Month] = true
			}
		}

		assignedWeekend := b.WeekendParent()
		b.AdvanceWeekendParent()

		var holidayEvents []domain.CalendarEvent
		hasBreakOn := make(map[string]bool, 3)

		for _, day := range days {
			k := DateKey(day)

			// Dia das Mães: se não cair no fim de semana da Mãe, a Mãe
			// fica apenas no domingo.
			if b.IsMothersDay(day) && assignedWeekend != domain.ParentMother {
				hasBreakOn[k] = true
				b.Add(domain.CalendarEvent{
					StartDate:  day,
					EndDate:    day,
					Type:       domain.EventTypeSpecialDayAdjust,
					Title:      "Dia das Mães (ajuste pontual)",
					Assigned:   domain.ParentMother,
					Notes:      "Fica apenas no dia com a Mãe, sem alterar o restante do fim de semana",
					IsOverride: true,
				})
			}

			// Dia dos Pais: se não cair no fim de semana do Pai, o Pai
			// fica apenas no domingo.
			if b.IsFathersDay(day) && assignedWeekend != domain.ParentFather {
				hasBreakOn[k] = true
				b.Add(domain.CalendarEvent{
					StartDate:  day,
					EndDate:    day,
					Type:       domain.EventTypeSpecialDayAdjust,
					Title:      "Dia dos Pais (ajuste pontual)",
					Assigned:   domain.ParentFather,
					Notes:      "Fica apenas no dia com o Pai, sem alterar o restante do fim de semana",
					IsOverride: true,
				})
			}

			// Feriado no fim de semana: exibe explicitamente e avança a
			// alternância de feriados.
			if h, isHoliday := b.HolidayOn(day); isHoliday {
				hasBreakOn[k] = true
				hParent := b.HolidayParentFor(day, h.Name)

				hTitle := "Feriado em fim de semana"
				if h.Name != "" {
					hTitle = fmt.Sprintf("Feriado em fim de semana - %s", h.Name)
				}

				notes := "Mantém com o mesmo responsável do final de semana"
				if hParent != assignedWeekend {
					notes = "Assume apenas no dia do feriado e retorna para concluir o fim de semana"
				}

				holidayEvents = append(holidayEvents, domain.CalendarEvent{
					StartDate:  day,
					EndDate:    day,
					Type:       domain.EventTypeHoliday,
					Title:      hTitle,
					Assigned:   hParent,
					Notes:      notes,
					IsOverride: true,
				})
			}
		}

		// Quebra o final de semana em sub-blocos contíguos ao redor dos
		// dias de quebra para manter a ordenação cronológica exata.
		var segStart, segPrev time.Time
		flushWeekendSegment := func() {
			if segStart.IsZero() {
				return
			}
			b.Add(domain.CalendarEvent{
				StartDate: segStart,
				EndDate:   segPrev,
				Type:      domain.EventTypeWeekend,
				Title:     "Final de semana",
				Assigned:  assignedWeekend,
			})
			segStart = time.Time{}
			segPrev = time.Time{}
		}

		for _, day := range days {
			if hasBreakOn[DateKey(day)] {
				flushWeekendSegment()
				continue
			}
			if segStart.IsZero() {
				segStart = day
			}
			segPrev = day
		}
		flushWeekendSegment()

		for _, ev := range holidayEvents {
			b.Add(ev)
		}
	}
	return nil
}

// emitVacationClosingDay emite o dia de encerramento quando o fim de
// semana cruza o fim de um mês de férias (ex.: domingo 01/08 após as
// férias de julho).
func (b *Builder) emitVacationClosingDay(weekendStart, weekendEnd time.Time) {
	for _, period := range b.Config.Vacations {
		if weekendEnd.Month() != period.Month+1 || weekendStart.Month() != period.Month {
			continue
		}
		halves, ok := b.VacationHalves(period.Month)
		if !ok {
			continue
		}
		lastDay := time.Date(b.Year, period.Month+1, 0, 0, 0, 0, 0, b.Location).Day()
		b.Add(domain.CalendarEvent{
			StartDate: weekendEnd,
			EndDate:   weekendEnd,
			Type:      domain.EventTypeVacationBlock,
			Title:     fmt.Sprintf("Férias de %s (%02d a %02d)", monthNamePT(period.Month), period.SplitDay+1, lastDay),
			Assigned:  halves[1],
			Notes:     fmt.Sprintf("%s de encerramento das férias de %s", weekdayNamePT(weekendEnd.Weekday()), monthNameLowerPT(period.Month)),
		})
	}
}

// emitReveillonWeekend trata o fim de semana do Réveillon (início em
// dezembro, fim em janeiro do ano seguinte): emite os dias dentro do ano
// base. O dia 31/12 fica com o genitor do próximo Réveillon
// (alternância), em continuidade com as férias de janeiro do ano
// seguinte; os demais dias seguem a alternância normal de fins de semana.
func (b *Builder) emitReveillonWeekend(days []time.Time) {
	if days[0].Month() != time.December || days[2].Month() != time.January {
		return
	}
	nextReveillonParent := b.ReveillonParent.Next()
	for _, day := range days {
		if day.Year() != b.Year {
			continue
		}
		if day.Day() == 31 {
			b.Add(domain.CalendarEvent{
				StartDate:  day,
				EndDate:    day,
				Type:       domain.EventTypeHoliday,
				Title:      "Réveillon",
				Assigned:   nextReveillonParent,
				Notes:      "Réveillon (alternância anual); continua nas férias de janeiro do ano seguinte",
				IsOverride: true,
			})
		} else {
			b.Add(domain.CalendarEvent{
				StartDate: day,
				EndDate:   day,
				Type:      domain.EventTypeWeekend,
				Title:     "Final de semana",
				Assigned:  b.WeekendParent(),
			})
			b.AdvanceWeekendParent()
		}
	}
}
