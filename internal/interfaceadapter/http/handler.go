package http

import (
	"custody-calendar-api/internal/interfaceadapter/exporter"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"custody-calendar-api/internal/domain"
	"custody-calendar-api/internal/usecase"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
const htmlContentType = "text/html; charset=utf-8"

type ScheduleHandler struct {
	useCase *usecase.GenerateScheduleUseCase
	loc     *time.Location
	ui      *UIHandler
}

func NewScheduleHandlerWithUI(uc *usecase.GenerateScheduleUseCase, loc *time.Location, footer exporter.FooterInfo) *ScheduleHandler {
	if loc == nil {
		loc = time.UTC
	}
	return &ScheduleHandler{
		useCase: uc,
		loc:     loc,
		ui:      NewUIHandler(footer),
	}
}

func (h *ScheduleHandler) RegisterRoutes(mux *http.ServeMux) {
	if h.ui == nil {
		h.ui = NewUIHandler(exporter.FooterInfo{})
	}
	mux.Handle("GET /", h.ui)
	mux.HandleFunc("POST /api/v1/custody-schedules/spreadsheet", h.Generate)
}

func (h *ScheduleHandler) Generate(w http.ResponseWriter, r *http.Request) {
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(r.Body)

	// Limita payload a 1 MB por segurança
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	format, err := resolveExportFormat(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req GenerateScheduleRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("JSON inválido: %v", err))
		return
	}

	input, err := req.ToUseCaseInput(h.loc)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.ExportFormat = format

	fileBytes, err := h.useCase.Execute(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidYear),
			errors.Is(err, domain.ErrInvalidHoliday),
			errors.Is(err, domain.ErrInvalidBirthday):
			writeJSONError(w, http.StatusBadRequest, err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, "erro ao gerar planilha")
		}
		return
	}

	filename := fmt.Sprintf("agenda-%d.%s", req.Year, format)
	switch format {
	case usecase.ExportFormatHTML:
		w.Header().Set("Content-Type", htmlContentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	default:
		w.Header().Set("Content-Type", xlsxContentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(fileBytes)
}

func resolveExportFormat(r *http.Request) (usecase.ExportFormat, error) {
	// query param tem precedência e valida estritamente
	if raw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format"))); raw != "" {
		return parseExportFormat(raw, "query format")
	}

	// header explícito X-Export-Format
	if raw := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Export-Format"))); raw != "" {
		return parseExportFormat(raw, "header X-Export-Format")
	}

	// fallback por accept (evita falso positivo com */*
	accept := strings.ToLower(r.Header.Get("Accept"))
	if acceptsHTML(accept) {
		return usecase.ExportFormatHTML, nil
	}

	return usecase.ExportFormatXLSX, nil
}

func parseExportFormat(raw, source string) (usecase.ExportFormat, error) {
	switch raw {
	case "xlsx":
		return usecase.ExportFormatXLSX, nil
	case "html":
		return usecase.ExportFormatHTML, nil
	default:
		return "", fmt.Errorf("formato inválido %q em %s: use xlsx ou html", raw, source)
	}
}

func acceptsHTML(accept string) bool {
	if accept == "" || !strings.Contains(accept, "text/html") {
		return false
	}

	const xlsxMIME = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	htmlQ := mediaTypeQuality(accept, "text/html")
	xlsxQ := mediaTypeQuality(accept, xlsxMIME)

	if strings.Contains(accept, xlsxMIME) && xlsxQ >= htmlQ {
		return false
	}
	return htmlQ > 0
}

func mediaTypeQuality(accept, target string) float64 {
	best := -1.0
	for _, part := range strings.Split(accept, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segments := strings.Split(part, ";")
		mediaType := strings.TrimSpace(segments[0])
		if mediaType != target {
			continue
		}
		q := 1.0
		for _, seg := range segments[1:] {
			seg = strings.TrimSpace(seg)
			if strings.HasPrefix(seg, "q=") {
				var parsed float64
				if _, err := fmt.Sscanf(strings.TrimPrefix(seg, "q="), "%f", &parsed); err == nil {
					q = parsed
				}
			}
		}
		if q > best {
			best = q
		}
	}
	if best < 0 {
		return 0
	}
	return best
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
