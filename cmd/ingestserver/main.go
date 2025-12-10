package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ingestServer struct {
	outDir string
}

func main() {
	port := flag.Int("port", 8081, "Port to listen on for ingest POSTs.")
	outDir := flag.String("out", "ingest-data", "Directory where captured payloads will be persisted.")
	flag.Parse()

	server := &ingestServer{outDir: *outDir}
	if err := os.MkdirAll(server.outDir, 0o755); err != nil {
		log.Fatalf("unable to create output directory %q: %v", server.outDir, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", server.handleIngest)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("collector listening on %s, writing payloads to %s", addr, server.outDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("ingest server stopped: %v", err)
	}
}

func (s *ingestServer) handleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST is supported", http.StatusMethodNotAllowed)
		return
	}

	topic := strings.TrimPrefix(r.URL.Path, "/")
	if topic == "" {
		http.Error(w, "missing topic path segment", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	if err := s.persistPayload(topic, body); err != nil {
		log.Printf("unable to persist payload for topic %q: %v", topic, err)
		http.Error(w, "failed to persist payload", http.StatusInternalServerError)
		return
	}

	log.Printf("captured topic=%s bytes=%d", topic, len(body))
	w.WriteHeader(http.StatusOK)
}

func (s *ingestServer) persistPayload(topic string, body []byte) error {
	slug := strings.ReplaceAll(topic, "/", "_")
	ts := time.Now().UTC().Format("20060102T150405.000Z07")
	filename := fmt.Sprintf("%s_%s.json", ts, slug)
	path := filepath.Join(s.outDir, filename)

	pretty := body
	if json.Valid(body) {
		var buf bytes.Buffer
		if err := json.Indent(&buf, body, "", "  "); err == nil {
			pretty = buf.Bytes()
		}
	}

	return os.WriteFile(path, pretty, 0o644)
}
