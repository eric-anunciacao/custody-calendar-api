package rules

import (
	"context"
	"testing"
	"time"

	"custody-calendar-api/internal/domain"
)

// Exemplo de teste isolado de regra: a ChristmasRule roda sozinha sobre
// um Builder mínimo, sem precisar gerar o cronograma inteiro.
func TestChristmasRuleParity(t *testing.T) {
	cases := map[int]domain.Parent{
		2026: domain.ParentMother, // ano par
		2027: domain.ParentFather, // ano ímpar
	}
	for year, want := range cases {
		b, err := NewBuilder(Params{Year: year, Location: time.UTC, Config: DefaultConfig()})
		if err != nil {
			t.Fatal(err)
		}
		if err := (ChristmasRule{}).Apply(context.Background(), b); err != nil {
			t.Fatal(err)
		}
		events := b.Events()
		if len(events) != 1 {
			t.Fatalf("ano %d: esperava 1 evento, veio %d", year, len(events))
		}
		ev := events[0]
		if ev.Assigned != want {
			t.Errorf("ano %d: Natal com %q, esperado %q", year, ev.Assigned, want)
		}
		if ev.StartDate.Day() != 24 || ev.EndDate.Day() != 26 {
			t.Errorf("ano %d: janela do Natal = %d a %d, esperado 24 a 26", year, ev.StartDate.Day(), ev.EndDate.Day())
		}
	}
}

// A alternância de feriados agrupa dias consecutivos de mesmo nome num
// único passo (Carnaval segunda e terça com o mesmo responsável).
func TestHolidayParentForGroupsSameName(t *testing.T) {
	loc := time.UTC
	d := func(month time.Month, day int) time.Time {
		return time.Date(2027, month, day, 0, 0, 0, 0, loc)
	}
	b, err := NewBuilder(Params{
		Year:               2027,
		Location:           loc,
		FirstHolidayParent: domain.ParentFather,
		Config:             DefaultConfig(),
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := b.HolidayParentFor(d(time.February, 8), "Carnaval"); got != domain.ParentFather {
		t.Errorf("Carnaval 08/02: %q, esperado PAI", got)
	}
	if got := b.HolidayParentFor(d(time.February, 9), "Carnaval"); got != domain.ParentFather {
		t.Errorf("Carnaval 09/02: %q, esperado PAI (mesmo passo da alternância)", got)
	}
	if got := b.HolidayParentFor(d(time.March, 26), "Paixão de Cristo (Sexta-feira Santa)"); got != domain.ParentMother {
		t.Errorf("Sexta-feira Santa: %q, esperado MÃE (fila avançou uma vez só)", got)
	}
}
