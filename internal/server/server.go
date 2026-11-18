package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/StrangerKLG/poweripscanner/internal/adapters"
	"github.com/StrangerKLG/poweripscanner/internal/exporter"
	"github.com/StrangerKLG/poweripscanner/internal/filter"
	"github.com/StrangerKLG/poweripscanner/internal/inventory"
	"github.com/StrangerKLG/poweripscanner/internal/model"
	"github.com/StrangerKLG/poweripscanner/internal/scanner"
	"github.com/StrangerKLG/poweripscanner/internal/webui"
)

type Server struct {
	Address string
	DataDir string
	mu      sync.RWMutex
	latest  model.Snapshot
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServer(http.FS(webui.Files())))
	mux.HandleFunc("POST /api/v1/scan", s.scan)
	mux.HandleFunc("GET /api/v1/results", s.results)
	mux.HandleFunc("GET /api/v1/export", s.export)
	mux.HandleFunc("GET /api/v1/adapters", s.adapters)
	mux.HandleFunc("POST /api/v1/ping", s.ping)
	mux.HandleFunc("POST /api/v1/ping-once", s.pingOnce)
	mux.HandleFunc("GET /api/v1/ping-stream", s.pingStream)
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "name": "PowerIPScanner"})
	})
	return mux
}

func decodeIP(r *http.Request) (string, error) {
	var request struct {
		IP string `json:"ip"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return "", err
	}
	if ip := strings.TrimSpace(request.IP); ip != "" {
		return ip, nil
	}
	return "", fmt.Errorf("IP address is required")
}

func (s *Server) adapters(w http.ResponseWriter, _ *http.Request) {
	networks, err := adapters.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, networks)
}

func (s *Server) ping(w http.ResponseWriter, r *http.Request) {
	ip, err := decodeIP(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	output, err := scanner.Ping(ctx, ip)
	writeJSON(w, http.StatusOK, map[string]any{"ip": ip, "success": err == nil, "output": output})
}

func (s *Server) pingOnce(w http.ResponseWriter, r *http.Request) {
	ip, err := decodeIP(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	elapsed, output, pingErr := scanner.PingOnce(ctx, ip)
	writeJSON(w, http.StatusOK, map[string]any{"ip": ip, "success": pingErr == nil, "latency_ms": elapsed.Milliseconds(), "output": output})
}

func (s *Server) pingStream(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimSpace(r.URL.Query().Get("ip"))
	if net.ParseIP(ip) == nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid IP address %q", ip))
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming is unavailable"))
		return
	}
	w.Header().Set("content-type", "text/event-stream; charset=utf-8")
	w.Header().Set("cache-control", "no-cache")
	w.Header().Set("x-accel-buffering", "no")
	encoder := json.NewEncoder(w)
	for sequence := 1; ; sequence++ {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		elapsed, output, pingErr := scanner.PingOnce(ctx, ip)
		cancel()
		payload := map[string]any{"sequence": sequence, "success": pingErr == nil, "latency_ms": elapsed.Milliseconds(), "output": strings.TrimSpace(output), "time": time.Now().Format("15:04:05")}
		fmt.Fprint(w, "data: ")
		if err := encoder.Encode(payload); err != nil {
			return
		}
		fmt.Fprint(w, "\n")
		flusher.Flush()
		select {
		case <-r.Context().Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func (s *Server) Run() error {
	if s.Address == "" {
		s.Address = "127.0.0.1:7070"
	}
	return http.ListenAndServe(s.Address, s.Handler())
}

func (s *Server) scan(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Network     string `json:"network"`
		Ports       string `json:"ports"`
		Concurrency int    `json:"concurrency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ports, err := scanner.ParsePorts(request.Ports)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if request.Concurrency == 0 {
		request.Concurrency = 64
	}
	engine, err := scanner.New(scanner.Options{Network: request.Network, Concurrency: request.Concurrency, Timeout: 1400 * time.Millisecond, TCPPorts: ports})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	snapshot, err := engine.Scan(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if _, err := (inventory.Store{Directory: s.DataDir}).Save(snapshot); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.mu.Lock()
	s.latest = snapshot
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, snapshot)
}

func (s *Server) results(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.latest)
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	snapshot := s.latest
	s.mu.RUnlock()
	status := r.URL.Query().Get("status")
	selected, _ := strconv.ParseBool(r.URL.Query().Get("selected"))
	snapshot.Hosts = filter.Hosts(snapshot.Hosts, status, selected)
	if raw := strings.TrimSpace(r.URL.Query().Get("ips")); raw != "" {
		wanted := map[string]bool{}
		for _, ip := range strings.Split(raw, ",") {
			wanted[strings.TrimSpace(ip)] = true
		}
		chosen := make([]model.Host, 0, len(wanted))
		for _, host := range snapshot.Hosts {
			if wanted[host.IP] {
				chosen = append(chosen, host)
			}
		}
		snapshot.Hosts = chosen
	}
	switch r.URL.Query().Get("format") {
	case "csv":
		w.Header().Set("content-type", "text/csv; charset=utf-8")
		w.Header().Set("content-disposition", `attachment; filename="pips-scan.csv"`)
		if err := exporter.CSV(w, snapshot.Hosts); err != nil {
			writeError(w, 500, err)
		}
	default:
		w.Header().Set("content-disposition", `attachment; filename="pips-scan.json"`)
		if err := exporter.JSON(w, snapshot); err != nil {
			writeError(w, 500, err)
		}
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func URL(address string) string { return fmt.Sprintf("http://%s", address) }
