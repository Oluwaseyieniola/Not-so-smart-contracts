package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web/index.html
var dashboardFiles embed.FS

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	content, err := fs.ReadFile(dashboardFiles, "web/index.html")
	if err != nil {
		http.Error(w, "Dashboard unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
