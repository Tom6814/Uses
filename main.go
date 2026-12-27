package main

import (
	"bytes"
	"compress/gzip"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

const version = "0.1.0"

//go:embed static/*
var embeddedStatic embed.FS

type server struct {
	store *Store
	token string
}

func main() {
	port := getenv("PORT", "8080")
	dataFile := getenv("DATA_FILE", "data/uses.json")
	tokenFile := getenv("ADMIN_TOKEN_FILE", "data/admin-token")

	store, err := NewStore(dataFile)
	if err != nil {
		log.Fatalf("load store: %v", err)
	}
	token, err := tokenOrFile(tokenFile)
	if err != nil {
		log.Fatalf("prepare admin token: %v", err)
	}
	if os.Getenv("ADMIN_TOKEN") == "" {
		log.Printf("ADMIN_TOKEN not set; generated token is stored in %s (mode 0600)", tokenFile)
	}

	staticRoot, err := fs.Sub(embeddedStatic, "static")
	if err != nil {
		log.Fatal(err)
	}
	app := &server{store: store, token: token}

	mux := http.NewServeMux()
	mux.HandleFunc("/", app.staticHandler(staticRoot))
	mux.HandleFunc("/api/data", app.publicData)
	mux.HandleFunc("/api/admin/items", app.adminItems)
	mux.HandleFunc("/api/admin/items/", app.adminItemByID)
	mux.Handle("/mcp", app.requireAuth(mcpHandler(store)))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	handler := securityHeaders(withGzip(mux))
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("uses listening on http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func (s *server) publicData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	data := s.store.Snapshot()
	public := make([]Item, 0, len(data.Items))
	for _, item := range data.Items {
		if !item.Draft {
			public = append(public, item)
		}
	}
	data.Items = public
	writeJSON(w, http.StatusOK, data)
}

func (s *server) adminItems(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		unauthorized(w)
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.Snapshot())
	case http.MethodPost:
		var item Item
		if !decodeJSON(w, r, &item) {
			return
		}
		created, err := s.store.Add(item)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *server) adminItemByID(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		unauthorized(w)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/admin/items/")
	if id == "" || strings.Contains(id, "/") {
		writeJSONError(w, http.StatusNotFound, "not found")
		return
	}
	switch r.Method {
	case http.MethodPatch:
		var patch ItemPatch
		if !decodeJSON(w, r, &patch) {
			return
		}
		updated, err := s.store.Update(id, patch)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, updated)
	case http.MethodDelete:
		removed, err := s.store.Delete(id)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, removed)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func (s *server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) authorized(r *http.Request) bool {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return false
	}
	got := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="uses"`)
	writeJSONError(w, http.StatusUnauthorized, "missing or invalid bearer token")
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *server) staticHandler(staticRoot fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		if clean == "/" {
			clean = "/index.html"
		}
		clean = strings.TrimPrefix(clean, "/")
		if _, err := fs.Stat(staticRoot, clean); err != nil {
			clean = "index.html"
		}
		b, err := fs.ReadFile(staticRoot, clean)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not found")
			return
		}
		if ext := path.Ext(clean); ext != "" {
			if typ := mime.TypeByExtension(ext); typ != "" {
				w.Header().Set("Content-Type", typ)
			}
		}
		if clean == "index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else if strings.HasPrefix(clean, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		http.ServeContent(w, r, clean, time.Time{}, bytes.NewReader(b))
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

type captureResponseWriter struct {
	header http.Header
	status int
	buf    bytes.Buffer
}

func newCaptureResponseWriter() *captureResponseWriter {
	return &captureResponseWriter{header: make(http.Header), status: http.StatusOK}
}

func (c *captureResponseWriter) Header() http.Header { return c.header }

func (c *captureResponseWriter) WriteHeader(status int) { c.status = status }

func (c *captureResponseWriter) Write(b []byte) (int, error) { return c.buf.Write(b) }

func withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.URL.Path == "/mcp" {
			next.ServeHTTP(w, r)
			return
		}
		capture := newCaptureResponseWriter()
		next.ServeHTTP(capture, r)

		for key, values := range capture.header {
			if strings.EqualFold(key, "Content-Length") {
				continue
			}
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		body := capture.buf.Bytes()
		contentType := capture.header.Get("Content-Type")
		compressible := strings.Contains(contentType, "text/") || strings.Contains(contentType, "json") || strings.Contains(contentType, "javascript") || strings.Contains(contentType, "svg")
		writeBody := r.Method != http.MethodHead && capture.status != http.StatusNoContent && capture.status != http.StatusNotModified
		if compressible && len(body) > 512 && writeBody {
			w.Header().Add("Vary", "Accept-Encoding")
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(capture.status)
			gz := gzip.NewWriter(w)
			_, _ = gz.Write(body)
			_ = gz.Close()
			return
		}
		w.WriteHeader(capture.status)
		if writeBody {
			_, _ = w.Write(body)
		}
	})
}
