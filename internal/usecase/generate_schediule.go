package usecase

import (
	"context"
	"custody-calendar-api/internal/domain"
	"fmt"
	"sort"
	"time"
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
}

func NewGenerateScheduleUseCase(exporters map[ExportFormat]ScheduleExporter) *GenerateScheduleUseCase {
	cloned := make(map[ExportFormat]ScheduleExporter, len(exporters))
	for k, v := range exporters {
		if v != nil {
			cloned[k] = v
		}
	}

	return &GenerateScheduleUseCase{exporters: cloned}
}

func (uc *GenerateScheduleUseCase) Execute(ctx context.Context, input GenerateScheduleInput) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if input.Year < 1900 || input.Year > 3000 {
		return nil, domain.ErrInvalidYear
	}

	loc := input.Location
	if loc == nil {
		loc = time.UTC
	}

	firstWeekend := normalizeParentOrDefault(input.FirstWeekendParent, domain.ParentFather)
	firstHoliday := normalizeParentOrDefault(input.FirstHolidayParent, domain.ParentFather)
	reveillonParent := normalizeParentOrDefault(input.ReveillonParent, domain.ParentFather)
	otherReveillonParent := reveillonParent.Next()

	// indexa feriados normalizados por YYYY-MM-DD
	holidayMap := make(map[string]domain.Holiday, len(input.Holidays))
	for _, h := range input.Holidays {
		if h.Date.IsZero() {
			return nil, domain.ErrInvalidHoliday
		}
		normalized := normalizeDate(h.Date, loc)
		holidayMap[dateKey(normalized)] = domain.Holiday{
			Date: normalized,
			Name: h.Name,
		}
	}

	// Valida e indexa aniversários (filhos, pai e mãe) por MM-DD no ano base
	birthdayMap := make(map[string][]domain.Birthday, len(input.Birthdays))
	for _, b := range input.Birthdays {
		if !b.Owner.IsValid() || b.Month < time.January || b.Month > time.December || b.Day < 1 || b.Day > 31 {
			return nil, domain.ErrInvalidBirthday
		}
		// Garante que a data existe no ano base (ex.: 29/02 em ano não bissexto)
		candidate := time.Date(input.Year, b.Month, b.Day, 0, 0, 0, 0, loc)
		if candidate.Month() != b.Month || candidate.Day() != b.Day {
			return nil, domain.ErrInvalidBirthday
		}
		key := monthDayKey(b.Month, b.Day)
		birthdayMap[key] = append(birthdayMap[key], b)
	}

	// Períodos de férias:
	// Janeiro: quem ficou no Reveillon fica de 01 a 15; o outro fica de 16 a 31
	// Julho repete janeiro (conforme o acordo): quem ficou de 01 a 15/01 fica de 01 a 15/07; quem ficou de 16 a 31/01 fica de 16 a 31/07
	janFirstHalfParent := reveillonParent
	janSecondHalfParent := otherReveillonParent
	julyFirstHalfParent := janFirstHalfParent
	julySecondHalfParent := janSecondHalfParent

	vacationParentFor := func(d time.Time) (domain.Parent, string, bool) {
		switch d.Month() {
		case time.January:
			if d.Day() <= 15 {
				return janFirstHalfParent, "Férias de Janeiro (1° período: 01 a 15)", true
			}
			return janSecondHalfParent, "Férias de Janeiro (2° período: 16 a 31)", true
		case time.July:
			if d.Day() <= 15 {
				return julyFirstHalfParent, "Férias de Julho (1° período: 01 a 15)", true
			}
			return julySecondHalfParent, "Férias de Julho (2° período: 16 a 31)", true
		default:
			return "", "", false
		}
	}

	var events []domain.CalendarEvent

	// 1. Registra blocos de férias (feriados dentro das férias são ignorados; aniversários sobrepõem o dia)
	vacationNotes := "Feriados nas férias ignorados; aniversários sobrepõem apenas o dia"

	uc.appendVacationBlockWithBirthdays(
		&events,
		time.Date(input.Year, time.January, 1, 0, 0, 0, 0, loc),
		time.Date(input.Year, time.January, 15, 0, 0, 0, 0, loc),
		janFirstHalfParent,
		"Férias de Janeiro (01 a 15)",
		vacationNotes,
		birthdayMap,
	)
	uc.appendVacationBlockWithBirthdays(
		&events,
		time.Date(input.Year, time.January, 16, 0, 0, 0, 0, loc),
		time.Date(input.Year, time.January, 31, 0, 0, 0, 0, loc),
		janSecondHalfParent,
		"Férias de Janeiro (16 a 31)",
		vacationNotes,
		birthdayMap,
	)
	uc.appendVacationBlockWithBirthdays(
		&events,
		time.Date(input.Year, time.July, 1, 0, 0, 0, 0, loc),
		time.Date(input.Year, time.July, 15, 0, 0, 0, 0, loc),
		julyFirstHalfParent,
		"Férias de Julho (01 a 15)",
		vacationNotes,
		birthdayMap,
	)
	uc.appendVacationBlockWithBirthdays(
		&events,
		time.Date(input.Year, time.July, 16, 0, 0, 0, 0, loc),
		time.Date(input.Year, time.July, 31, 0, 0, 0, 0, loc),
		julySecondHalfParent,
		"Férias de Julho (16 a 31)",
		vacationNotes,
		birthdayMap,
	)

	// 2. Registra aniversários:
	// - PAI -> responsável PAI
	// - MÃE -> responsável MÃE
	// - FILHO -> ano par: PAI | ano ímpar: MÃE (domain.BirthdayParentForEvenOddYear)
	for _, bList := range birthdayMap {
		for _, b := range bList {
			bDate := time.Date(input.Year, b.Month, b.Day, 0, 0, 0, 0, loc)
			_, vacLabel, inVacation := vacationParentFor(bDate)
			assigned := b.Owner.AssignedParent(input.Year)

			var notes string
			switch b.Owner {
			case domain.BirthdayOwnerFather:
				notes = "Aniversário do Pai"
			case domain.BirthdayOwnerMother:
				notes = "Aniversário da Mãe"
			default:
				notes = "Aniversário do filho"
			}

			if inVacation {
				notes = fmt.Sprintf("Sobrepõe %s apenas neste dia; %s", vacLabel, notes)
			}

			label := "Aniversário"
			if b.Person != "" {
				label = fmt.Sprintf("Aniversário - %s", b.Person)
			}

			events = append(events, domain.CalendarEvent{
				StartDate:  bDate,
				EndDate:    bDate,
				Type:       domain.EventTypeBirthday,
				Title:      label,
				Assigned:   assigned,
				Notes:      notes,
				IsOverride: true,
			})
		}
	}

	// Normaliza datas opcionais do Dia das Mães e Dia dos Pais
	var mothersDayKey, fathersDayKey string
	if !input.MothersDayDate.IsZero() {
		mothersDayKey = dateKey(normalizeDate(input.MothersDayDate, loc))
	}
	if !input.FathersDayDate.IsZero() {
		fathersDayKey = dateKey(normalizeDate(input.FathersDayDate, loc))
	}

	// Natal: 24/12 às 09:00 até 26/12 às 09:00 — sobrepõe todas as outras regras
	// Anos pares: Mãe | Anos ímpares: Pai (mesma lógica de paridade do acordo)
	parentForEvenOddYear := domain.ParentForEvenOddYear(input.Year)
	christmasStart := time.Date(input.Year, time.December, 24, 0, 0, 0, 0, loc)
	christmasEnd := time.Date(input.Year, time.December, 26, 0, 0, 0, 0, loc)
	events = append(events, domain.CalendarEvent{
		StartDate:  christmasStart,
		EndDate:    christmasEnd,
		Type:       domain.EventTypeHoliday,
		Title:      "Natal",
		Assigned:   parentForEvenOddYear,
		Notes:      "Sobrepõe todas as demais regras no período",
		IsOverride: true,
	})

	isChristmasPeriod := func(d time.Time) bool {
		return d.Month() == time.December && d.Day() >= 24 && d.Day() <= 26
	}

	// Percorre o ano buscando finais de semana (sexta a domingo) fora dos meses de férias (jan/jul)
	weekendParent := firstWeekend
	holidayParent := firstHoliday
	var postJanVacationSynced, postJulyVacationSynced bool

	// Feriados de vários dias com o mesmo nome (ex.: Carnaval, segunda e
	// terça) contam como um único passo na alternância de feriados: os dias
	// consecutivos ficam com o mesmo genitor e a fila avança uma só vez.
	var lastHolidayDate time.Time
	var lastHolidayName string
	var lastHolidayParent domain.Parent
	holidayParentFor := func(d time.Time, name string) domain.Parent {
		if name != "" && name == lastHolidayName && d.Equal(lastHolidayDate.AddDate(0, 0, 1)) {
			lastHolidayDate = d
			return lastHolidayParent
		}
		p := holidayParent
		holidayParent = holidayParent.Next()
		lastHolidayDate = d
		lastHolidayName = name
		lastHolidayParent = p
		return p
	}

	start := time.Date(input.Year, time.January, 1, 0, 0, 0, 0, loc)
	end := time.Date(input.Year, time.December, 31, 0, 0, 0, 0, loc)

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Feriados fora de finais de semana (ignora férias e período de Natal)
		if h, isHoliday := holidayMap[dateKey(d)]; isHoliday && !isChristmasPeriod(d) {
			_, _, inVacation := vacationParentFor(d)
			isWeekendDay := d.Weekday() == time.Friday || d.Weekday() == time.Saturday || d.Weekday() == time.Sunday

			if !inVacation && !isWeekendDay {
				hParent := holidayParentFor(d, h.Name)

				hTitle := fmt.Sprintf("Feriado - %s", h.Name)
				if h.Name == "" {
					hTitle = "Feriado"
				}

				events = append(events, domain.CalendarEvent{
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

		// Finais de semana iniciam na sexta-feira e vão até domingo
		if d.Weekday() == time.Friday {
			friday := d
			saturday := d.AddDate(0, 0, 1)
			sunday := saturday.AddDate(0, 0, 1)

			// Em janeiro e julho vigora o regime de férias (1-15 / 16-31).
			// Fins de semana que cruzam a fronteira das férias (ex.: sexta
			// 30/07 a domingo 01/08) não podem ser simplesmente descartados:
			// o domingo fora do mês de férias fecha o período com quem ficou
			// na 2ª metade das férias, sem troca extra.
			if friday.Month() == time.January || friday.Month() == time.July ||
				sunday.Month() == time.January || sunday.Month() == time.July {
				if sunday.Month() == time.February && friday.Month() == time.January {
					events = append(events, domain.CalendarEvent{
						StartDate: sunday,
						EndDate:   sunday,
						Type:      domain.EventTypeVacationBlock,
						Title:     "Férias de Janeiro (16 a 31)",
						Assigned:  janSecondHalfParent,
						Notes:     "Domingo de encerramento das férias de janeiro",
					})
				}
				if sunday.Month() == time.August && friday.Month() == time.July {
					events = append(events, domain.CalendarEvent{
						StartDate: sunday,
						EndDate:   sunday,
						Type:      domain.EventTypeVacationBlock,
						Title:     "Férias de Julho (16 a 31)",
						Assigned:  julySecondHalfParent,
						Notes:     "Domingo de encerramento das férias de julho",
					})
				}
				// Fim de semana do Réveillon (sexta em dezembro, domingo em
				// janeiro do ano seguinte): emite os dias dentro do ano base.
				// O dia 31/12 fica com o genitor do próximo Réveillon
				// (alternância), em continuidade com as férias de janeiro
				// do ano seguinte; um eventual dia 30/12 (sexta) segue a
				// alternância normal de fins de semana.
				if friday.Month() == time.December && sunday.Month() == time.January {
					nextReveillonParent := reveillonParent.Next()
					for _, day := range []time.Time{friday, saturday, sunday} {
						if day.Year() != input.Year {
							continue
						}
						if day.Day() == 31 {
							events = append(events, domain.CalendarEvent{
								StartDate:  day,
								EndDate:    day,
								Type:       domain.EventTypeHoliday,
								Title:      "Réveillon",
								Assigned:   nextReveillonParent,
								Notes:      "Réveillon (alternância anual); continua nas férias de janeiro do ano seguinte",
								IsOverride: true,
							})
						} else {
							events = append(events, domain.CalendarEvent{
								StartDate: day,
								EndDate:   day,
								Type:      domain.EventTypeWeekend,
								Title:     "Final de semana",
								Assigned:  weekendParent,
							})
							weekendParent = weekendParent.Next()
						}
					}
				}
				continue
			}

			// Natal sobrepõe o final de semana quando houver interseção
			if isChristmasPeriod(friday) || isChristmasPeriod(saturday) || isChristmasPeriod(sunday) {
				continue
			}

			// Garante que o primeiro final de semana após cada período de férias
			// seja do outro genitor em relação a quem ficou na 2ª metade das férias
			if friday.Month() == time.February && !postJanVacationSynced {
				weekendParent = janSecondHalfParent.Next()
				postJanVacationSynced = true
			}
			if friday.Month() == time.August && !postJulyVacationSynced {
				weekendParent = julySecondHalfParent.Next()
				postJulyVacationSynced = true
			}

			assignedWeekend := weekendParent
			weekendParent = weekendParent.Next()

			days := []time.Time{friday, saturday, sunday}
			var holidayEvents []domain.CalendarEvent
			hasBreakOn := make(map[string]bool, 3)

			for _, day := range days {
				k := dateKey(day)

				// Dia das Mães: se não cair no fim de semana da Mãe, a Mãe fica apenas no domingo
				if k == mothersDayKey && assignedWeekend != domain.ParentMother {
					hasBreakOn[k] = true
					events = append(events, domain.CalendarEvent{
						StartDate:  day,
						EndDate:    day,
						Type:       domain.EventTypeSpecialDayAdjust,
						Title:      "Dia das Mães (ajuste pontual)",
						Assigned:   domain.ParentMother,
						Notes:      "Fica apenas no dia com a Mãe, sem alterar o restante do fim de semana",
						IsOverride: true,
					})
				}

				// Dia das Pais: se não cair no fim de semana da Pai, o Pai fica apenas no domingo
				if k == fathersDayKey && assignedWeekend != domain.ParentFather {
					hasBreakOn[k] = true
					events = append(events, domain.CalendarEvent{
						StartDate:  day,
						EndDate:    day,
						Type:       domain.EventTypeSpecialDayAdjust,
						Title:      "Dia dos Pais (ajuste pontual)",
						Assigned:   domain.ParentFather,
						Notes:      "Fica apenas no dia com o Pai, sem alterar o restante do fim de semana",
						IsOverride: true,
					})
				}

				// Feriado no fim de semana: exibe explicitamente e avança a alternância de feriados
				if h, isHoliday := holidayMap[k]; isHoliday {
					hasBreakOn[k] = true
					hParent := holidayParentFor(day, h.Name)

					hTitle := "Feriado em fim de semana"
					if h.Name != "" {
						hTitle = fmt.Sprintf("Feriado em fim de semana - %s", h.Name)
					}

					isDiffParent := hParent != assignedWeekend
					notes := "Mantém com o mesmo responsável do final de semana"
					if isDiffParent {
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

			// Quebra o final de semana em sub-blocos contíguos ao redor de feriados
			// para manter a ordenação cronológica exata na planilha
			var segStart, segPrev time.Time
			flushWeekendSegment := func() {
				if segStart.IsZero() {
					return
				}
				events = append(events, domain.CalendarEvent{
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
				if hasBreakOn[dateKey(day)] {
					flushWeekendSegment()
					continue
				}
				if segStart.IsZero() {
					segStart = day
				}
				segPrev = day
			}
			flushWeekendSegment()

			events = append(events, holidayEvents...)
		}
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i].StartDate.Equal(events[j].StartDate) {
			return events[i].Type < events[j].Type
		}
		return events[i].StartDate.Before(events[j].StartDate)
	})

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

func normalizeParentOrDefault(p, fallback domain.Parent) domain.Parent {
	if p == domain.ParentFather || p == domain.ParentMother {
		return p
	}
	return fallback
}

func normalizeDate(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

func dateKey(t time.Time) string {
	return t.Format("2006-01-02")
}

func monthDayKey(m time.Month, day int) string {
	return fmt.Sprintf("%02d-%02d", int(m), day)
}

func (uc *GenerateScheduleUseCase) appendVacationBlockWithBirthdays(
	events *[]domain.CalendarEvent,
	start, end time.Time,
	assigned domain.Parent,
	title, notes string,
	birthdayMap map[string][]domain.Birthday,
) {
	hasBirthdayOn := make(map[string]bool)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if len(birthdayMap[monthDayKey(d.Month(), d.Day())]) > 0 {
			hasBirthdayOn[dateKey(d)] = true
		}
	}

	var segStart, segPrev time.Time
	flushSegment := func() {
		if segStart.IsZero() {
			return
		}
		*events = append(*events, domain.CalendarEvent{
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
		if hasBirthdayOn[dateKey(d)] {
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
