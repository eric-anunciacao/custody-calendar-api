package exporter

import (
	"context"
	"strings"
	"testing"
	"time"

	"custody-calendar-api/internal/domain"
)

// Garante que o HTML gerado continua funcionando em prévias de chat,
// onde localStorage pode ser bloqueado e handlers inline (onclick)
// podem ser removidos/bloqueados.
func TestHTMLExporterPreviewSafe(t *testing.T) {
	exporter := NewHTMLExporter(FooterInfo{})

	events := []domain.CalendarEvent{
		{
			StartDate: time.Date(2027, time.March, 5, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2027, time.March, 7, 0, 0, 0, 0, time.UTC),
			Type:      domain.EventTypeWeekend,
			Title:     "Fim de semana",
			Assigned:  domain.ParentFather,
		},
	}

	out, err := exporter.Export(context.Background(), 2027, events)
	if err != nil {
		t.Fatalf("Export retornou erro: %v", err)
	}
	html := string(out)

	if strings.Contains(html, "onclick=") {
		t.Error("HTML gerado não deve conter handlers inline (onclick=); use addEventListener")
	}
	if strings.Contains(html, "const savedTheme = localStorage.getItem") {
		t.Error("leitura de localStorage sem proteção pode matar o script em prévias de chat; use safeStorage")
	}
	for _, want := range []string{
		"safeStorage",
		`id="btn-clear-filters"`,
		`id="btn-print"`,
		`themeBtn.addEventListener("click", toggleTheme)`,
		"applyFilters();",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML gerado deveria conter %q", want)
		}
	}
}
