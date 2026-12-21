// Package rules isola as regras de convivência do gerador de cronogramas.
//
// Cada regra é uma unidade independente que lê e escreve no Builder
// compartilhado. O caso de uso apenas monta o Builder, executa as regras
// na ordem de precedência e exporta o resultado — ele não conhece os
// detalhes de nenhuma regra.
//
// Para adaptar o cronograma a outra realidade, basta substituir, remover
// ou adicionar regras na lista passada ao caso de uso (ver DefaultRules),
// sem tocar no orquestrador.
package rules

import (
	"context"
	"fmt"
	"sort"
	"time"

	"custody-calendar-api/internal/domain"
)

// Rule é uma regra de convivência isolada. Apply recebe o Builder com o
// estado compartilhado (índices de feriados e aniversários, contadores de
// alternância e os eventos emitidos até aqui) e acrescenta os eventos da
// sua responsabilidade.
//
// A ordem das regras na lista define a precedência: regras posteriores
// podem sobrepor dias já cobertos por regras anteriores (por exemplo, o
// Natal sobrepõe fins de semana).
type Rule interface {
	Name() string
	Apply(ctx context.Context, b *Builder) error
}

// Params reúne os dados de entrada necessários para montar o Builder.
type Params struct {
	Year               int
	Location           *time.Location
	Holidays           []domain.Holiday
	Birthdays          []domain.Birthday
	FirstWeekendParent domain.Parent
	FirstHolidayParent domain.Parent
	ReveillonParent    domain.Parent
	MothersDayDate     time.Time
	FathersDayDate     time.Time
	Config             Config
}

// Builder carrega o estado compartilhado entre as regras durante a
// geração de um cronograma.
type Builder struct {
	Year     int
	Location *time.Location
	Config   Config

	ReveillonParent domain.Parent

	holidays      map[string]domain.Holiday
	birthdays     map[string][]domain.Birthday
	mothersDayKey string
	fathersDayKey string

	// vacationHalves guarda, por mês de férias, os responsáveis da
	// primeira e da segunda metade, já resolvidos a partir do Réveillon.
	vacationHalves map[time.Month][2]domain.Parent

	// Contadores de alternância, avançados pelas regras conforme os
	// eventos são emitidos.
	weekendParent     domain.Parent
	holidayParent     domain.Parent
	lastHolidayDate   time.Time
	lastHolidayName   string
	lastHolidayParent domain.Parent

	events []domain.CalendarEvent
}

// NewBuilder valida os parâmetros e monta os índices usados pelas regras.
func NewBuilder(p Params) (*Builder, error) {
	if p.Year < 1900 || p.Year > 3000 {
		return nil, domain.ErrInvalidYear
	}

	loc := p.Location
	if loc == nil {
		loc = time.UTC
	}

	cfg := p.Config
	if len(cfg.Vacations) == 0 && cfg.ChristmasStartDay == 0 {
		cfg = DefaultConfig()
	}

	b := &Builder{
		Year:            p.Year,
		Location:        loc,
		Config:          cfg,
		ReveillonParent: normalizeParentOrDefault(p.ReveillonParent, domain.ParentFather),
		holidays:        make(map[string]domain.Holiday, len(p.Holidays)),
		birthdays:       make(map[string][]domain.Birthday, len(p.Birthdays)),
		weekendParent:   normalizeParentOrDefault(p.FirstWeekendParent, domain.ParentFather),
		holidayParent:   normalizeParentOrDefault(p.FirstHolidayParent, domain.ParentFather),
	}

	// Indexa feriados normalizados por YYYY-MM-DD.
	for _, h := range p.Holidays {
		if h.Date.IsZero() {
			return nil, domain.ErrInvalidHoliday
		}
		normalized := NormalizeDate(h.Date, loc)
		b.holidays[DateKey(normalized)] = domain.Holiday{
			Date: normalized,
			Name: h.Name,
		}
	}

	// Valida e indexa aniversários (filhos, pai e mãe) por MM-DD no ano base.
	for _, bd := range p.Birthdays {
		if !bd.Owner.IsValid() || bd.Month < time.January || bd.Month > time.December || bd.Day < 1 || bd.Day > 31 {
			return nil, domain.ErrInvalidBirthday
		}
		// Garante que a data existe no ano base (ex.: 29/02 em ano não bissexto).
		candidate := time.Date(p.Year, bd.Month, bd.Day, 0, 0, 0, 0, loc)
		if candidate.Month() != bd.Month || candidate.Day() != bd.Day {
			return nil, domain.ErrInvalidBirthday
		}
		key := monthDayKey(bd.Month, bd.Day)
		b.birthdays[key] = append(b.birthdays[key], bd)
	}

	if !p.MothersDayDate.IsZero() {
		b.mothersDayKey = DateKey(NormalizeDate(p.MothersDayDate, loc))
	}
	if !p.FathersDayDate.IsZero() {
		b.fathersDayKey = DateKey(NormalizeDate(p.FathersDayDate, loc))
	}

	b.vacationHalves = cfg.resolveVacationHalves(b.ReveillonParent)

	return b, nil
}

// Add acrescenta um evento ao cronograma em construção.
func (b *Builder) Add(ev domain.CalendarEvent) {
	b.events = append(b.events, ev)
}

// Events devolve os eventos emitidos pelas regras, ordenados por data de
// início e tipo, prontos para exportação.
func (b *Builder) Events() []domain.CalendarEvent {
	events := append([]domain.CalendarEvent(nil), b.events...)
	sort.Slice(events, func(i, j int) bool {
		if events[i].StartDate.Equal(events[j].StartDate) {
			return events[i].Type < events[j].Type
		}
		return events[i].StartDate.Before(events[j].StartDate)
	})
	return events
}

// Date monta uma data no ano base e na localização do Builder.
func (b *Builder) Date(month time.Month, day int) time.Time {
	return time.Date(b.Year, month, day, 0, 0, 0, 0, b.Location)
}

// HolidayOn devolve o feriado registrado na data, se houver.
func (b *Builder) HolidayOn(d time.Time) (domain.Holiday, bool) {
	h, ok := b.holidays[DateKey(d)]
	return h, ok
}

// BirthdaysOn devolve os aniversários registrados na data.
func (b *Builder) BirthdaysOn(d time.Time) []domain.Birthday {
	return b.birthdays[monthDayKey(d.Month(), d.Day())]
}

// AllBirthdays devolve todos os aniversários registrados, em ordem de
// mês e dia.
func (b *Builder) AllBirthdays() []domain.Birthday {
	var all []domain.Birthday
	for _, list := range b.birthdays {
		all = append(all, list...)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Month != all[j].Month {
			return all[i].Month < all[j].Month
		}
		return all[i].Day < all[j].Day
	})
	return all
}

// IsMothersDay informa se a data é o Dia das Mães informado.
func (b *Builder) IsMothersDay(d time.Time) bool {
	return b.mothersDayKey != "" && DateKey(d) == b.mothersDayKey
}

// IsFathersDay informa se a data é o Dia dos Pais informado.
func (b *Builder) IsFathersDay(d time.Time) bool {
	return b.fathersDayKey != "" && DateKey(d) == b.fathersDayKey
}

// VacationParentFor devolve o responsável de férias pela data, o rótulo
// do período e se a data está em mês de férias.
func (b *Builder) VacationParentFor(d time.Time) (domain.Parent, string, bool) {
	period, ok := b.Config.vacationPeriod(d.Month())
	if !ok {
		return "", "", false
	}
	halves := b.vacationHalves[d.Month()]
	monthName := monthNamePT(d.Month())
	if d.Day() <= period.SplitDay {
		return halves[0], fmt.Sprintf("Férias de %s (1° período: %02d a %02d)", monthName, 1, period.SplitDay), true
	}
	lastDay := time.Date(b.Year, d.Month()+1, 0, 0, 0, 0, 0, b.Location).Day()
	return halves[1], fmt.Sprintf("Férias de %s (2° período: %02d a %02d)", monthName, period.SplitDay+1, lastDay), true
}

// VacationHalves devolve os responsáveis das duas metades do mês de
// férias informado.
func (b *Builder) VacationHalves(month time.Month) ([2]domain.Parent, bool) {
	halves, ok := b.vacationHalves[month]
	return halves, ok
}

// IsVacationMonth informa se o mês é um mês de férias configurado.
func (b *Builder) IsVacationMonth(month time.Month) bool {
	_, ok := b.Config.vacationPeriod(month)
	return ok
}

// IsChristmasPeriod informa se a data está dentro da janela do Natal.
func (b *Builder) IsChristmasPeriod(d time.Time) bool {
	return d.Month() == time.December &&
		d.Day() >= b.Config.ChristmasStartDay &&
		d.Day() <= b.Config.ChristmasEndDay
}

// IsWeekendDay informa se a data cai no fim de semana configurado
// (três dias a partir de Config.WeekendStart).
func (b *Builder) IsWeekendDay(d time.Time) bool {
	offset := (int(d.Weekday()) - int(b.Config.WeekendStart) + 7) % 7
	return offset <= 2
}

// WeekendParent devolve o próximo responsável da alternância de fins de
// semana, sem avançá-la.
func (b *Builder) WeekendParent() domain.Parent {
	return b.weekendParent
}

// AdvanceWeekendParent avança a alternância de fins de semana.
func (b *Builder) AdvanceWeekendParent() {
	b.weekendParent = b.weekendParent.Next()
}

// SetWeekendParent redefine o próximo responsável da alternância de fins
// de semana (usado na sincronização após as férias).
func (b *Builder) SetWeekendParent(p domain.Parent) {
	b.weekendParent = p
}

// HolidayParentFor devolve o responsável pelo feriado na data, avançando
// a alternância de feriados. Feriados de vários dias com o mesmo nome
// (ex.: Carnaval, segunda e terça) contam como um único passo: os dias
// consecutivos ficam com o mesmo genitor e a fila avança uma só vez.
func (b *Builder) HolidayParentFor(d time.Time, name string) domain.Parent {
	if name != "" && name == b.lastHolidayName && d.Equal(b.lastHolidayDate.AddDate(0, 0, 1)) {
		b.lastHolidayDate = d
		return b.lastHolidayParent
	}
	p := b.holidayParent
	b.holidayParent = b.holidayParent.Next()
	b.lastHolidayDate = d
	b.lastHolidayName = name
	b.lastHolidayParent = p
	return p
}

// NormalizeDate zera o horário da data na localização informada.
func NormalizeDate(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

// DateKey formata a data como YYYY-MM-DD.
func DateKey(t time.Time) string {
	return t.Format("2006-01-02")
}

func monthDayKey(m time.Month, day int) string {
	return fmt.Sprintf("%02d-%02d", int(m), day)
}

func normalizeParentOrDefault(p, fallback domain.Parent) domain.Parent {
	if p == domain.ParentFather || p == domain.ParentMother {
		return p
	}
	return fallback
}
