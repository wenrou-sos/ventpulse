package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"ventpulse/internal/application"
	"ventpulse/internal/domain"
)

type API struct {
	s *application.Service
	l *slog.Logger
}

func New(s *application.Service, l *slog.Logger) http.Handler {
	a := &API{s: s, l: l}
	m := http.NewServeMux()
	m.HandleFunc("GET /api/v1/healthz", a.health)
	m.HandleFunc("GET /api/v1/readyz", a.ready)
	m.HandleFunc("GET /api/v1/topologies", a.topologies)
	m.HandleFunc("POST /api/v1/topologies", a.createTopology)
	m.HandleFunc("GET /api/v1/topologies/{id}", a.topology)
	m.HandleFunc("POST /api/v1/topologies/{id}/nodes", a.node)
	m.HandleFunc("POST /api/v1/topologies/{id}/routes", a.route)
	m.HandleFunc("POST /api/v1/topologies/{id}/devices", a.device)
	m.HandleFunc("POST /api/v1/topologies/{id}/sensors", a.sensor)
	m.HandleFunc("POST /api/v1/topologies/{id}/publish", a.publish)
	m.HandleFunc("GET /api/v1/anomalies", a.anomalies)
	m.HandleFunc("GET /api/v1/anomalies/{id}", a.anomaly)
	m.HandleFunc("POST /api/v1/readings", a.reading)
	m.Handle("/", webHandler())
	return a.wrap(m)
}
func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	write(w, 200, map[string]string{"状态": "健康"})
}
func (a *API) ready(w http.ResponseWriter, _ *http.Request) {
	if !a.s.Ready() {
		fail(w, domain.ErrConflict)
		return
	}
	write(w, 200, map[string]string{"状态": "就绪"})
}
func actor(r *http.Request) string {
	v, e := url.QueryUnescape(r.Header.Get("X-Actor"))
	if e != nil {
		return ""
	}
	return strings.TrimSpace(v)
}
func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return domain.Invalid("请求正文", "JSON 不正确")
	}
	return nil
}
func write(w http.ResponseWriter, c int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(c)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, e error) {
	c := 500
	if errors.Is(e, domain.ErrInvalid) {
		c = 400
	} else if errors.Is(e, domain.ErrForbidden) {
		c = 403
	} else if errors.Is(e, domain.ErrConflict) {
		c = 409
	} else if errors.Is(e, domain.ErrNotFound) {
		c = 404
	}
	write(w, c, map[string]any{"错误": map[string]string{"消息": e.Error()}})
}
func (a *API) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		a.l.Info("HTTP 请求", "方法", r.Method, "路径", r.URL.Path)
	})
}
