package exporter

import (
	"bytes"
	"context"
	"custody-calendar-api/internal/domain"
	_ "embed"
	"fmt"
	"html/template"
	"time"
)

//go:embed templates/schedule.html.tmpl
var scheduleHTMLTemplate string

var parsedScheduleTemplate = template.Must(template.New("schedule").Parse(scheduleHTMLTemplate))

type FooterInfo struct {
	AuthorName  string
	AuthorURL   string
	AuthorEmail string
	RepoName    string
	RepoURL     string
	HasFooter   bool
}

type HTMLExporter struct {
	footer FooterInfo
}

func NewHTMLExporter(footer FooterInfo) *HTMLExporter {
	footer.HasFooter = footer.AuthorName != "" || footer.AuthorURL != "" || footer.RepoName != "" || footer.RepoURL != ""
	return &HTMLExporter{footer: footer}
}

type htmlRow struct {
	StartDate          string
	EndDate            string
	Assigned           string
	AssignedBadgeClass string
	WeekdayLabel       string
	TypeLabel          string
	TypeBadgeClass     string
	Title              string
	Notes              string
}

type htmlViewData struct {
	Year        int
	TotalCount  int
	FatherCount int
	MotherCount int
	Rows        []htmlRow
	Footer      FooterInfo
}

func (e *HTMLExporter) Export(ctx context.Context, year int, events []domain.CalendarEvent) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rows := make([]htmlRow, 0, len(events))
	var fatherCount, motherCount int

	for _, event := range events {
		assigned := string(event.Assigned)
		assignedBadge := "badge-father"
		switch event.Assigned {
		case domain.ParentMother:
			assignedBadge = "badge-mother"
			motherCount++
		case domain.ParentFather:
			assignedBadge = "badge-father"
			fatherCount++

		}

		typeLabel, typeBadge := mapEventTypeToHTML(event.Type)

		rows = append(rows, htmlRow{
			StartDate:          event.StartDate.Format("02/01/2006"),
			EndDate:            event.EndDate.Format("02/01/2006"),
			Assigned:           assigned,
			AssignedBadgeClass: assignedBadge,
			WeekdayLabel:       formatWeekdayRangePT(event.StartDate, event.EndDate),
			TypeLabel:          typeLabel,
			TypeBadgeClass:     typeBadge,
			Title:              event.Title,
			Notes:              event.Notes,
		})
	}

	data := htmlViewData{
		Year:        year,
		TotalCount:  len(rows),
		FatherCount: fatherCount,
		MotherCount: motherCount,
		Rows:        rows,
		Footer:      e.footer,
	}

	var buf bytes.Buffer
	if err := parsedScheduleTemplate.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("renderizar template html: %w", err)
	}
	return buf.Bytes(), nil
}

func mapEventTypeToHTML(eventType domain.EventType) (label, badgeClass string) {
	switch eventType {
	case domain.EventTypeVacationBlock:
		return "FÉRIAS", "badge-ferias"
	case domain.EventTypeHoliday, domain.EventTypeSpecialDayAdjust:
		return "FERIADO", "badge-feriado"
	case domain.EventTypeBirthday:
		return "ANIVERSÁRIO", "badge-aniversario"
	case domain.EventTypeWeekend:
		return "FIM DE SEMANA", "badge-fim_semana"
	default:
		return string(eventType), "badge-feriado"
	}
}

func formatWeekdayPT(d time.Time) string {
	switch d.Weekday() {
	case time.Sunday:
		return "Domingo"
	case time.Monday:
		return "Segunda"
	case time.Tuesday:
		return "Terça"
	case time.Wednesday:
		return "Quarta"
	case time.Thursday:
		return "Quinta"
	case time.Friday:
		return "Sexta"
	case time.Saturday:
		return "Sábado"
	default:
		return ""
	}
}

func formatWeekdayRangePT(start, end time.Time) string {
	s := formatWeekdayPT(start)
	if start.Equal(end) {
		return s
	}
	return s + " a " + formatWeekdayPT(end)
}
