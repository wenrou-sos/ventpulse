package httpapi

import (
	"net/http"
	"ventpulse/internal/application"
	"ventpulse/internal/domain"
)

func (a *API) topologies(w http.ResponseWriter, r *http.Request) {
	v, e := a.s.Topologies(r.Context())
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, map[string]any{"拓扑": v})
}
func (a *API) topology(w http.ResponseWriter, r *http.Request) {
	v, e := a.s.Topology(r.Context(), domain.ID(r.PathValue("id")))
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) createTopology(w http.ResponseWriter, r *http.Request) {
	var i application.CreateTopologyInput
	if e := decode(r, &i); e != nil {
		fail(w, e)
		return
	}
	v, e := a.s.CreateTopology(r.Context(), actor(r), i)
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 201, v)
}
func (a *API) node(w http.ResponseWriter, r *http.Request) {
	var i application.NodeInput
	if e := decode(r, &i); e != nil {
		fail(w, e)
		return
	}
	v, e := a.s.AddNode(r.Context(), actor(r), domain.ID(r.PathValue("id")), i)
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) route(w http.ResponseWriter, r *http.Request) {
	var i application.RouteInput
	if e := decode(r, &i); e != nil {
		fail(w, e)
		return
	}
	v, e := a.s.AddRoute(r.Context(), actor(r), domain.ID(r.PathValue("id")), i)
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) device(w http.ResponseWriter, r *http.Request) {
	var i application.DeviceInput
	if e := decode(r, &i); e != nil {
		fail(w, e)
		return
	}
	v, e := a.s.AddDevice(r.Context(), actor(r), domain.ID(r.PathValue("id")), i)
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) sensor(w http.ResponseWriter, r *http.Request) {
	var i application.SensorInput
	if e := decode(r, &i); e != nil {
		fail(w, e)
		return
	}
	v, e := a.s.AddSensor(r.Context(), actor(r), domain.ID(r.PathValue("id")), i)
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) publish(w http.ResponseWriter, r *http.Request) {
	v, e := a.s.PublishTopology(r.Context(), actor(r), domain.ID(r.PathValue("id")))
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) anomalies(w http.ResponseWriter, r *http.Request) {
	v, e := a.s.Anomalies(r.Context())
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, map[string]any{"异常": v})
}
func (a *API) anomaly(w http.ResponseWriter, r *http.Request) {
	v, e := a.s.Anomaly(r.Context(), domain.ID(r.PathValue("id")))
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 200, v)
}
func (a *API) reading(w http.ResponseWriter, r *http.Request) {
	var i application.ReadingInput
	if e := decode(r, &i); e != nil {
		fail(w, e)
		return
	}
	v, e := a.s.Ingest(r.Context(), i)
	if e != nil {
		fail(w, e)
		return
	}
	write(w, 202, map[string]any{"异常": v})
}
