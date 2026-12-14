package domain

import "time"

type Parent string

const (
	ParentFather Parent = "PAI"
	ParentMother Parent = "MÃE"
)

func (p Parent) Next() Parent {
	if p == ParentFather {
		return ParentMother
	}
	return ParentFather
}

// ParentForEvenOddYear retorna o responsável pela data conforme a paridade do ano:
// anos pares -> Mãe; anos ímpares -> Pai.
func ParentForEvenOddYear(year int) Parent {
	if year%2 == 0 {
		return ParentMother
	}
	return ParentFather
}

type BirthdayOwner string

const (
	BirthdayOwnerFather BirthdayOwner = "PAI"
	BirthdayOwnerMother BirthdayOwner = "MÃE"
	BirthdayOwnerChild  BirthdayOwner = "FILHO"
)

func (o BirthdayOwner) IsValid() bool {
	switch o {
	case BirthdayOwnerFather, BirthdayOwnerMother, BirthdayOwnerChild:
		return true
	default:
		return false
	}
}

func (o BirthdayOwner) AssignedParent(year int) Parent {
	switch o {
	case BirthdayOwnerFather:
		return ParentFather
	case BirthdayOwnerMother:
		return ParentMother
	default:
		return BirthdayParentForEvenOddYear(year)
	}
}

// BirthdayParentForEvenOddYear retorna o responsável pela data de aniversário dos filhos conforme a paridade do ano:
// anos pares -> Pai; anos ímpares -> Mãe.
func BirthdayParentForEvenOddYear(year int) Parent {
	if year%2 == 0 {
		return ParentFather
	}
	return ParentMother
}

type EventType string

const (
	EventTypeWeekend          EventType = "FIM_SEMANA"
	EventTypeHoliday          EventType = "FERIADO"
	EventTypeBirthday         EventType = "ANIVERSARIO"
	EventTypeSpecialDayAdjust EventType = "AJUSTE_DATA_ESPECIAL"
	EventTypeVacationBlock    EventType = "FERIAS"
)

type Birthday struct {
	Person string
	Owner  BirthdayOwner
	Month  time.Month
	Day    int
}

type Holiday struct {
	Date time.Time
	Name string
}

type CalendarEvent struct {
	StartDate  time.Time
	EndDate    time.Time
	Type       EventType
	Title      string
	Assigned   Parent
	Notes      string
	IsOverride bool
}
