package usecase

import (
	"context"
	"testing"
	"time"

	"custody-calendar-api/internal/domain"
)

type captureExporter struct {
	events []domain.CalendarEvent
}

func (c *captureExporter) Export(ctx context.Context, year int, events []domain.CalendarEvent) ([]byte, error) {
	c.events = events
	return []byte("ok"), nil
}

func TestGenerate2027Boundaries(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	d := func(month time.Month, day int) time.Time {
		return time.Date(2027, month, day, 0, 0, 0, 0, loc)
	}
	capture := &captureExporter{}
	uc := NewGenerateScheduleUseCase(map[ExportFormat]ScheduleExporter{
		ExportFormatHTML: capture,
	})
	_, err = uc.Execute(context.Background(), GenerateScheduleInput{
		Year:     2027,
		Location: loc,
		Holidays: []domain.Holiday{
			{Date: d(time.January, 1), Name: "Confraternização Universal"},
			{Date: d(time.February, 8), Name: "Carnaval"},
			{Date: d(time.February, 9), Name: "Carnaval"},
			{Date: d(time.March, 26), Name: "Paixão de Cristo (Sexta-feira Santa)"},
			{Date: d(time.April, 21), Name: "Tiradentes"},
			{Date: d(time.May, 1), Name: "Dia Mundial do Trabalho"},
			{Date: d(time.May, 27), Name: "Corpus Christi"},
			{Date: d(time.September, 7), Name: "Independência do Brasil"},
			{Date: d(time.October, 12), Name: "Nossa Senhora Aparecida"},
			{Date: d(time.November, 2), Name: "Finados"},
			{Date: d(time.November, 15), Name: "Proclamação da República"},
			{Date: d(time.November, 20), Name: "Dia Nacional de Zumbi e da Consciência Negra"},
			{Date: d(time.December, 25), Name: "Natal"},
		},
		Birthdays: []domain.Birthday{
			{Person: "Tania", Owner: domain.BirthdayOwnerMother, Month: time.January, Day: 7},
			{Person: "Isabelle", Owner: domain.BirthdayOwnerChild, Month: time.June, Day: 28},
			{Person: "Pedro", Owner: domain.BirthdayOwnerChild, Month: time.July, Day: 27},
			{Person: "Eric", Owner: domain.BirthdayOwnerFather, Month: time.July, Day: 28},
		},
		FirstWeekendParent: domain.ParentFather,
		FirstHolidayParent: domain.ParentFather,
		ReveillonParent:    domain.ParentFather,
		MothersDayDate:     d(time.May, 9),
		FathersDayDate:     d(time.August, 8),
		ExportFormat:       ExportFormatHTML,
	})
	if err != nil {
		t.Fatal(err)
	}

	assigned := map[string]domain.Parent{}
	for _, ev := range capture.events {
		for day := ev.StartDate; !day.After(ev.EndDate); day = day.AddDate(0, 0, 1) {
			key := day.Format("2006-01-02")
			if prev, dup := assigned[key]; dup && prev != ev.Assigned {
				t.Errorf("dia %s com dois responsáveis: %s e %s", key, prev, ev.Assigned)
			}
			assigned[key] = ev.Assigned
		}
	}

	cases := map[string]domain.Parent{
		"2027-02-08": domain.ParentFather, // Carnaval (segunda)
		"2027-02-09": domain.ParentFather, // Carnaval (terça): mesmo passo da alternância
		"2027-04-21": domain.ParentFather, // Tiradentes: fila de feriados não inverte
		"2027-05-01": domain.ParentMother, // Dia do Trabalho: alternância de feriados
		"2027-07-01": domain.ParentFather, // férias de julho repetem janeiro (acordo)
		"2027-07-15": domain.ParentFather, // último dia do 1º período de julho
		"2027-07-16": domain.ParentMother, // 1º dia do 2º período de julho
		"2027-07-31": domain.ParentMother, // último dia das férias de julho
		"2027-08-01": domain.ParentMother, // domingo de encerramento das férias de julho
		"2027-12-26": domain.ParentFather, // Natal 24 a 26/12
		"2027-12-31": domain.ParentMother, // Réveillon: próximo na alternância anual
	}
	for key, want := range cases {
		if got := assigned[key]; got != want {
			t.Errorf("%s: responsável = %q, esperado %q", key, got, want)
		}
	}

	// Nenhuma sexta, sábado ou domingo de 2027 pode ficar sem responsável.
	for day := d(time.January, 1); day.Year() == 2027; day = day.AddDate(0, 0, 1) {
		switch day.Weekday() {
		case time.Friday, time.Saturday, time.Sunday:
			if _, ok := assigned[day.Format("2006-01-02")]; !ok {
				t.Errorf("dia de fim de semana sem responsável: %s", day.Format("2006-01-02"))
			}
		}
	}

	totals := map[domain.Parent]int{}
	for _, p := range assigned {
		totals[p]++
	}
	t.Logf("eventos: %d; dias cobertos: PAI=%d MÃE=%d", len(capture.events), totals[domain.ParentFather], totals[domain.ParentMother])
}
