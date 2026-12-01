package server

import (
	"net/http"
	"time"

	"emmcguard/internal/writeattribution"
)

func (s *Server) attributionLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	var lastSample time.Time
	for {
		now := time.Now()
		active := now.Unix()-s.lastAttributionHit.Load() <= 40
		if active || now.Sub(lastSample) >= time.Minute {
			s.attribution.Sample(s.settings.Get().EnableProcessIO)
			lastSample = now
		}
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
	s.lastAttributionHit.Store(time.Now().Unix())
	writeJSON(w, http.StatusOK, s.attribution.Snapshot(s.settings.Get().EnableProcessIO))
}

func (s *Server) handleAttributionCron(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.attribution == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, s.cronInspector.Snapshot(s.cfg.ProcRoot))
}
