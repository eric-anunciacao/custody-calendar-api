package http

import (
	"fmt"
	"strings"
	"time"

	"custody-calendar-api/internal/domain"
	"custody-calendar-api/internal/usecase"
)

type HolidayRequest struct {
	Date string `json:"date"` // Formato esperado: "YYYY-MM-DD"
	Name string `json:"name"`
}

type BirthdayRequest struct {
	Person string `json:"person"` // Ex.: "Pedro", "Isabelle", "Eric"
	Owner  string `json:"owner"`  // "PAI", "MÃE" (ou "MAE") ou "FILHO"
	Month  int    `json:"month"`  // 1 a 12
	Day    int    `json:"day"`    // 1 a 31
}

type GenerateScheduleRequest struct {
	Year               int               `json:"year"`
	Holidays           []HolidayRequest  `json:"holidays"`
	Birthdays          []BirthdayRequest `json:"birthdays"`
	FirstWeekendParent string            `json:"first_weekend_parent,omitempty"` // "PAI" ou "MÃE"
	FirstHolidayParent string            `json:"first_holiday_parent,omitempty"` // "PAI" ou "MÃE"
	ReveillonParent    string            `json:"reveillon_parent,omitempty"`     // "PAI" ou "MÃE"
	MothersDayDate     string            `json:"mothers_day_date,omitempty"`     // "YYYY-MM-DD"
	FathersDayDate     string            `json:"fathers_day_date,omitempty"`     // "YYYY-MM-DD"
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (r GenerateScheduleRequest) ToUseCaseInput(loc *time.Location) (usecase.GenerateScheduleInput, error) {
	if loc == nil {
		loc = time.UTC
	}

	holidays := make([]domain.Holiday, 0, len(r.Holidays))
	for i, h := range r.Holidays {
		parsedDate, err := parseDateInLocation(h.Date, loc)
		if err != nil {
			return usecase.GenerateScheduleInput{}, fmt.Errorf("feriado na posição %d inválido: %w", i, err)
		}
		holidays = append(holidays, domain.Holiday{
			Date: parsedDate,
			Name: strings.TrimSpace(h.Name),
		})
	}

	birthdays := make([]domain.Birthday, 0, len(r.Birthdays))
	for i, b := range r.Birthdays {
		owner, err := parseBirthdayOwner(b.Owner)
		if err != nil {
			return usecase.GenerateScheduleInput{}, fmt.Errorf("aniversário na posição %d com owner inválido: %w", i, err)
		}
		if b.Month < 1 || b.Month > 12 || b.Day < 1 || b.Day > 31 {
			return usecase.GenerateScheduleInput{}, fmt.Errorf("aniversário na posição %d com mês/dia inválido", i)
		}
		birthdays = append(birthdays, domain.Birthday{
			Person: strings.TrimSpace(b.Person),
			Owner:  owner,
			Month:  time.Month(b.Month),
			Day:    b.Day,
		})
	}

	var mothersDay time.Time
	if strings.TrimSpace(r.MothersDayDate) != "" {
		d, err := parseDateInLocation(r.MothersDayDate, loc)
		if err != nil {
			return usecase.GenerateScheduleInput{}, fmt.Errorf("data do Dia das Mães inválida: %w", err)
		}
		mothersDay = d
	}

	var fathersDay time.Time
	if strings.TrimSpace(r.FathersDayDate) != "" {
		d, err := parseDateInLocation(r.FathersDayDate, loc)
		if err != nil {
			return usecase.GenerateScheduleInput{}, fmt.Errorf("data do Dia dos Pais inválida: %w", err)
		}
		fathersDay = d
	}

	firstWeekend, err := parseOptionalParent(r.FirstWeekendParent)
	if err != nil {
		return usecase.GenerateScheduleInput{}, fmt.Errorf("first_weekend_parent inválido: %w", err)
	}

	firstHoliday, err := parseOptionalParent(r.FirstHolidayParent)
	if err != nil {
		return usecase.GenerateScheduleInput{}, fmt.Errorf("first_holiday_parent inválido: %w", err)
	}

	reveillonParent, err := parseOptionalParent(r.ReveillonParent)
	if err != nil {
		return usecase.GenerateScheduleInput{}, fmt.Errorf("reveillon_parent inválido: %w", err)
	}

	return usecase.GenerateScheduleInput{
		Year:               r.Year,
		Holidays:           holidays,
		Birthdays:          birthdays,
		Location:           loc,
		FirstWeekendParent: firstWeekend,
		FirstHolidayParent: firstHoliday,
		ReveillonParent:    reveillonParent,
		MothersDayDate:     mothersDay,
		FathersDayDate:     fathersDay,
	}, nil
}

func parseDateInLocation(value string, loc *time.Location) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	t, err := time.ParseInLocation("2006-01-02", trimmed, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("use o formato YYYY-MM-DD: %w", err)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc), nil
}

func parseOptionalParent(value string) (domain.Parent, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	switch normalized {
	case "":
		return "", nil
	case "PAI":
		return domain.ParentFather, nil
	case "MÃE", "MAE":
		return domain.ParentMother, nil
	default:
		return "", fmt.Errorf("esperado PAI ou MÃE")
	}
}

func parseBirthdayOwner(value string) (domain.BirthdayOwner, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "PAI":
		return domain.BirthdayOwnerFather, nil
	case "MÃE", "MAE":
		return domain.BirthdayOwnerMother, nil
	case "FILHO", "FILHA":
		return domain.BirthdayOwnerChild, nil
	default:
		return "", fmt.Errorf("esperado API, MÃE ou FILHO")
	}
}
