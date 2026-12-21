package rules

import (
	"strings"
	"time"

	"custody-calendar-api/internal/domain"
)

// VacationPeriod descreve um mês de férias dividido em duas metades:
// os dias 1..SplitDay formam a primeira metade e os demais, a segunda.
type VacationPeriod struct {
	Month    time.Month
	SplitDay int
}

// Config reúne os parâmetros algorítmicos simples das regras padrão —
// os "botões" que outra família provavelmente ajustaria sem precisar
// escrever código. Regras com lógica diferente entram como Rule novas.
type Config struct {
	// Vacations lista os meses de férias, na ordem do ano.
	Vacations []VacationPeriod

	// VacationRepeatFirst faz os meses de férias seguintes repetirem os
	// responsáveis do primeiro mês (no acordo atual, julho repete
	// janeiro). Se falso, a primeira metade alterna a cada mês.
	VacationRepeatFirst bool

	// ChristmasStartDay e ChristmasEndDay delimitam a janela do Natal
	// em dezembro (no acordo atual, 24 a 26).
	ChristmasStartDay int
	ChristmasEndDay   int

	// WeekendStart é o primeiro dia do fim de semana (no acordo atual,
	// sexta-feira; o fim de semana cobre três dias).
	WeekendStart time.Weekday
}

// DefaultConfig devolve a configuração do acordo de convivência atual.
func DefaultConfig() Config {
	return Config{
		Vacations: []VacationPeriod{
			{Month: time.January, SplitDay: 15},
			{Month: time.July, SplitDay: 15},
		},
		VacationRepeatFirst: true,
		ChristmasStartDay:   24,
		ChristmasEndDay:     26,
		WeekendStart:        time.Friday,
	}
}

func (c Config) vacationPeriod(month time.Month) (VacationPeriod, bool) {
	for _, p := range c.Vacations {
		if p.Month == month {
			return p, true
		}
	}
	return VacationPeriod{}, false
}

// resolveVacationHalves resolve os responsáveis das metades de cada mês
// de férias a partir de quem ficou no Réveillon: quem ficou no Réveillon
// fica na primeira metade do primeiro mês; o outro, na segunda.
func (c Config) resolveVacationHalves(reveillonParent domain.Parent) map[time.Month][2]domain.Parent {
	halves := make(map[time.Month][2]domain.Parent, len(c.Vacations))
	firstHalf := reveillonParent
	for i, p := range c.Vacations {
		if i > 0 && !c.VacationRepeatFirst {
			firstHalf = firstHalf.Next()
		}
		halves[p.Month] = [2]domain.Parent{firstHalf, firstHalf.Next()}
	}
	return halves
}

var monthNamesPT = map[time.Month]string{
	time.January:   "Janeiro",
	time.February:  "Fevereiro",
	time.March:     "Março",
	time.April:     "Abril",
	time.May:       "Maio",
	time.June:      "Junho",
	time.July:      "Julho",
	time.August:    "Agosto",
	time.September: "Setembro",
	time.October:   "Outubro",
	time.November:  "Novembro",
	time.December:  "Dezembro",
}

func monthNamePT(m time.Month) string {
	return monthNamesPT[m]
}

func monthNameLowerPT(m time.Month) string {
	return strings.ToLower(monthNamesPT[m])
}

var weekdayNamesPT = map[time.Weekday]string{
	time.Sunday:    "Domingo",
	time.Monday:    "Segunda-feira",
	time.Tuesday:   "Terça-feira",
	time.Wednesday: "Quarta-feira",
	time.Thursday:  "Quinta-feira",
	time.Friday:    "Sexta-feira",
	time.Saturday:  "Sábado",
}

func weekdayNamePT(w time.Weekday) string {
	return weekdayNamesPT[w]
}
