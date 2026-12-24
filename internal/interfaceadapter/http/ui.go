package http

import (
	"custody-calendar-api/internal/interfaceadapter/exporter"
	_ "embed"
	"html/template"
	"net/http"
	"sync"
)

//go:embed index.html
var indexHtmlTemplate string

var (
	parseIndexOnce sync.Once
	indexTmpl      *template.Template
	indexTmplErr   error
)

type uiPageData struct {
	Footer exporter.FooterInfo
}

type UIHandler struct {
	footer exporter.FooterInfo
}

func NewUIHandler(footer exporter.FooterInfo) *UIHandler {
	return &UIHandler{footer: footer}
}

func (h *UIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	parseIndexOnce.Do(func() {
		indexTmpl, indexTmplErr = template.New("index").Parse(indexHtmlTemplate)
	})
	if indexTmplErr != nil {
		http.Error(w, "Erro ao carregar interface", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}

	data := uiPageData{
		Footer: normalizeFooterInfo(h.footer),
	}

	w.WriteHeader(http.StatusOK)
	_ = indexTmpl.Execute(w, data)
}

func normalizeFooterInfo(f exporter.FooterInfo) exporter.FooterInfo {
	if !f.HasFooter && (f.AuthorName != "" || f.AuthorEmail != "" || f.AuthorURL != "" || f.RepoName != "" || f.RepoURL != "") {
		f.HasFooter = true
	}

	return f
}

func ServeUI(w http.ResponseWriter, r *http.Request) {
	(&UIHandler{}).ServeHTTP(w, r)
}
