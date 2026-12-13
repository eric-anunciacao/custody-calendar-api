package exporter

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"custody-calendar-api/internal/domain"
)

const (
	mainSheetName    = "Cronograma"
	summarySheetName = "Resumo"
)

type ExcelizeExporter struct{}

func NewExcelizeExporter() *ExcelizeExporter {
	return &ExcelizeExporter{}
}

func (e *ExcelizeExporter) Export(ctx context.Context, year int, events []domain.CalendarEvent) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	defer func() {
		_ = f.Close()
	}()

	// Renomeia a aba padrão para o cronograma principal
	defaultSheet := f.GetSheetName(0)
	if defaultSheet != mainSheetName {
		if err := f.SetSheetName(defaultSheet, mainSheetName); err != nil {
			return nil, fmt.Errorf("renomear aba principal: %w", err)
		}
	}

	styles, err := createStyles(f)
	if err != nil {
		return nil, fmt.Errorf("criar estilos da planilha: %w", err)
	}

	if err := e.writeScheduleSheet(ctx, f, year, events, styles); err != nil {
		return nil, err
	}

	if err := e.writeSummarySheet(ctx, f, year, events, styles); err != nil {
		return nil, err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("gerar buffer xlsx: %w", err)
	}

	return buf.Bytes(), nil
}

type sheetStyles struct {
	title          int
	subtitle       int
	header         int
	cell           int
	centerCell     int
	fatherBadge    int
	motherBadge    int
	overrideLeft   int
	overrideCenter int
	summaryLabel   int
	summaryValue   int
}

func createStyles(f *excelize.File) (*sheetStyles, error) {
	var err error
	s := &sheetStyles{}

	s.title, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#1E3A5F"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left", Indent: 1},
	})
	if err != nil {
		return nil, err
	}

	s.subtitle, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Size: 10, Color: "#334155"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#F1F5F9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left", Indent: 1},
	})
	if err != nil {
		return nil, err
	}

	s.header, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0F172A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center", WrapText: true},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.cell, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left", WrapText: true},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.centerCell, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center", WrapText: true},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.fatherBadge, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#1D4ED8"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#DBEAFE"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center"},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.motherBadge, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#9D174D"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#FCE7F3"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center"},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.overrideLeft, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#78350F"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#FEF3C7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left", WrapText: true},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.overrideCenter, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#78350F"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#FEF3C7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center", WrapText: true},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.summaryLabel, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#F8FAFC"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left"},
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	s.summaryValue, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "right"},
		NumFmt:    0,
		Border:    defaultBorders(),
	})
	if err != nil {
		return nil, err
	}

	return s, nil
}

func defaultBorders() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "#CBD5E1", Style: 1},
		{Type: "right", Color: "#CBD5E1", Style: 1},
		{Type: "top", Color: "#CBD5E1", Style: 1},
		{Type: "bottom", Color: "#CBD5E1", Style: 1},
	}
}

func (e *ExcelizeExporter) writeScheduleSheet(
	ctx context.Context,
	f *excelize.File,
	year int,
	events []domain.CalendarEvent,
	styles *sheetStyles,
) error {
	titleText := fmt.Sprintf("CRONOGRAMA DE CONVIVÊNCIA E GUARDA — ANO BASE %d", year)
	subtitleText := "Fins de semana: Sex a Dom | Feriados nas férias ignorados | Aniversários sobrepõem o dia específico"

	if err := f.SetCellValue(mainSheetName, "A1", titleText); err != nil {
		return err
	}
	if err := f.MergeCell(mainSheetName, "A1", "G1"); err != nil {
		return err
	}
	if err := f.SetRowStyle(mainSheetName, 1, 1, styles.title); err != nil {
		return err
	}
	if err := f.SetRowHeight(mainSheetName, 1, 28); err != nil {
		return err
	}

	if err := f.SetCellValue(mainSheetName, "A2", subtitleText); err != nil {
		return err
	}
	if err := f.MergeCell(mainSheetName, "A2", "G2"); err != nil {
		return err
	}
	if err := f.SetRowStyle(mainSheetName, 2, 2, styles.subtitle); err != nil {
		return err
	}
	if err := f.SetRowHeight(mainSheetName, 2, 20); err != nil {
		return err
	}

	headers := []string{
		"Data Início",
		"Data Fim",
		"Dia da Semana",
		"Tipo",
		"Descrição / Evento",
		"Responsável",
		"Observações",
	}

	headerRow := 4
	for colIdx, h := range headers {
		cell, err := excelize.CoordinatesToCellName(colIdx+1, headerRow)
		if err != nil {
			return err
		}
		if err := f.SetCellValue(mainSheetName, cell, h); err != nil {
			return err
		}
		if err := f.SetCellStyle(mainSheetName, cell, cell, styles.header); err != nil {
			return err
		}
	}
	if err := f.SetRowHeight(mainSheetName, headerRow, 24); err != nil {
		return err
	}

	row := headerRow + 1
	for _, ev := range events {
		if err := ctx.Err(); err != nil {
			return err
		}

		startStr := formatDate(ev.StartDate)
		endStr := formatDate(ev.EndDate)
		weekdayStr := formatWeekdayRange(ev.StartDate, ev.EndDate)
		//timeRange := formatTimeRange(ev.StartTime, ev.EndTime)

		values := []any{
			startStr,
			endStr,
			weekdayStr,
			string(ev.Type),
			ev.Title,
			string(ev.Assigned),
			//timeRange,
			ev.Notes,
		}

		for colIdx, val := range values {
			cell, err := excelize.CoordinatesToCellName(colIdx+1, row)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(mainSheetName, cell, val); err != nil {
				return err
			}

			styleToUse := styles.cell
			switch colIdx {
			case 0, 1, 2, 3, 6:
				if ev.IsOverride {
					styleToUse = styles.overrideCenter
				} else {
					styleToUse = styles.centerCell
				}
			case 4, 7:
				if ev.IsOverride {
					styleToUse = styles.overrideLeft
				} else {
					styleToUse = styles.cell
				}
			case 5:
				switch ev.Assigned {
				case domain.ParentFather:
					styleToUse = styles.fatherBadge
				case domain.ParentMother:
					styleToUse = styles.motherBadge
				default:
					if ev.IsOverride {
						styleToUse = styles.overrideCenter
					} else {
						styleToUse = styles.centerCell
					}
				}
			}

			if err := f.SetCellStyle(mainSheetName, cell, cell, styleToUse); err != nil {
				return err
			}
		}

		if err := f.SetRowHeight(mainSheetName, row, 22); err != nil {
			return err
		}
		row++
	}

	lastDataRow := row - 1
	if lastDataRow < headerRow {
		lastDataRow = headerRow
	}

	lastCol, err := excelize.ColumnNumberToName(len(headers))
	if err != nil {
		return err
	}
	autoFilterRange := fmt.Sprintf("A%d:%s%d", headerRow, lastCol, lastDataRow)
	if err := f.AutoFilter(mainSheetName, autoFilterRange, nil); err != nil {
		return err
	}

	if err := f.SetPanes(mainSheetName, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      headerRow,
		TopLeftCell: fmt.Sprintf("A%d", headerRow+1),
		ActivePane:  "bottomLeft",
	}); err != nil {
		return err
	}

	colWidths := map[string]float64{
		"A": 14,
		"B": 14,
		"C": 18,
		"D": 22,
		"E": 38,
		"F": 15,
		"G": 48,
	}
	for col, width := range colWidths {
		if err := f.SetColWidth(mainSheetName, col, col, width); err != nil {
			return err
		}
	}

	return nil
}

func (e *ExcelizeExporter) writeSummarySheet(
	ctx context.Context,
	f *excelize.File,
	year int,
	events []domain.CalendarEvent,
	styles *sheetStyles,
) error {
	if _, err := f.NewSheet(summarySheetName); err != nil {
		return err
	}

	if err := f.SetCellValue(summarySheetName, "A1", fmt.Sprintf("RESUMO — ANO BASE %d", year)); err != nil {
		return err
	}
	if err := f.MergeCell(summarySheetName, "A1", "B1"); err != nil {
		return err
	}
	if err := f.SetRowStyle(summarySheetName, 1, 1, styles.title); err != nil {
		return err
	}
	if err := f.SetRowHeight(summarySheetName, 1, 26); err != nil {
		return err
	}

	var fatherCount, motherCount, weekendCount, birthdayCount, overrideCount int
	for _, ev := range events {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch ev.Assigned {
		case domain.ParentFather:
			fatherCount++
		case domain.ParentMother:
			motherCount++
		}
		switch ev.Type {
		case domain.EventTypeWeekend:
			weekendCount++
		case domain.EventTypeBirthday:
			birthdayCount++
		}
		if ev.IsOverride {
			overrideCount++
		}
	}

	rows := []struct {
		label string
		value int
	}{
		{"Total de registros no cronograma", len(events)},
		{"Registros atribuídos ao PAI", fatherCount},
		{"Registros atribuídos à MÃE", motherCount},
		{"Fins de semana (Sex a Dom)", weekendCount},
		{"Aniversários registrados", birthdayCount},
		{"Ajustes / sobreposições de data", overrideCount},
	}

	currentRow := 3
	for _, r := range rows {
		cLabel := fmt.Sprintf("A%d", currentRow)
		cVal := fmt.Sprintf("B%d", currentRow)

		if err := f.SetCellValue(summarySheetName, cLabel, r.label); err != nil {
			return err
		}
		if err := f.SetCellValue(summarySheetName, cVal, r.value); err != nil {
			return err
		}
		if err := f.SetCellStyle(summarySheetName, cLabel, cLabel, styles.summaryLabel); err != nil {
			return err
		}
		if err := f.SetCellStyle(summarySheetName, cVal, cVal, styles.summaryValue); err != nil {
			return err
		}
		if err := f.SetRowHeight(summarySheetName, currentRow, 21); err != nil {
			return err
		}
		currentRow++
	}

	if err := f.SetColWidth(summarySheetName, "A", "A", 38); err != nil {
		return err
	}
	if err := f.SetColWidth(summarySheetName, "B", "B", 16); err != nil {
		return err
	}

	return nil
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006")
}

func formatWeekdayRange(start, end time.Time) string {
	if start.IsZero() {
		return ""
	}
	if end.IsZero() || start.Equal(end) {
		return weekdayPT(start.Weekday())
	}
	return fmt.Sprintf("%s a %s", weekdayPT(start.Weekday()), weekdayPT(end.Weekday()))
}

func formatTimeRange(startTime, endTime string) string {
	s := strings.TrimSpace(startTime)
	e := strings.TrimSpace(endTime)
	if s != "" && e != "" {
		return fmt.Sprintf("%s às %s", s, e)
	}
	if s != "" {
		return s
	}
	if e != "" {
		return e
	}
	return "-"
}

func weekdayPT(wd time.Weekday) string {
	switch wd {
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
