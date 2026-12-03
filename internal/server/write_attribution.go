package server

import (
	"net/http"
	"strconv"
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

func (s *Server) handleWriteHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.attribution == nil {
		http.NotFound(w, r)
		return
	}
	now := time.Now()
	var selected time.Time
	if value := r.URL.Query().Get("at"); value != "" {
		unix, err := strconv.ParseInt(value, 10, 64)
		if err != nil || unix <= 0 {
			http.Error(w, "invalid window time", http.StatusBadRequest)
			return
		}
		selected = time.Unix(unix, 0)
	}
	s.lastAttributionHit.Store(now.Unix())
	trace := s.cfg.CronTrace && s.settings.Get().EnableProcessIO
	writeJSON(w, http.StatusOK, s.attribution.History(now, selected, trace))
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
	s.lastCronHit.Store(time.Now().Unix())
	out := s.cronInspector.Snapshot(s.cfg.ProcRoot)
	if s.settings.Get().EnableProcessIO {
		out.Writes = s.attribution.CronTaskWrites()
		if s.cfg.CronTrace {
			trace := s.attribution.CronTrace()
			out.Trace = &trace
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAttributionCronTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.attribution == nil || !s.settings.Get().EnableProcessIO {
		http.NotFound(w, r)
		return
	}
	s.lastCronHit.Store(time.Now().Unix())
	detail, ok := s.attribution.CronTaskDetails(r.URL.Query().Get("task"))
	if !ok {
		http.Error(w, "invalid task name", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) cronWriteLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var last time.Time
	for {
		now := time.Now()
		if s.settings.Get().EnableProcessIO &&
			(now.Unix()-s.lastCronHit.Load() <= 20 || now.Sub(last) >= 5*time.Second) {
			s.attribution.SampleCronWrites(now)
			last = now
		}
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
		}
	}
}
