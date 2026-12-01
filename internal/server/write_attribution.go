package server

import (
	"net/http"
	"time"

	"emmcguard/internal/writeattribution"
)

func (s *Server) attributionLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		s.attribution.Sample(s.settings.Get().EnableProcessIO)
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) handleWriteAttribution(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.attribution == nil {
		writeJSON(w, http.StatusOK, writeattribution.Snapshot{})
		return
	}
	writeJSON(w, http.StatusOK, s.attribution.Snapshot(s.settings.Get().EnableProcessIO))
}
