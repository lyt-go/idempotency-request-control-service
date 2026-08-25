package handler

import (
	"net/http"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/httpx"
)

func (s *Server) registerKeyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/keys", s.createKey)
	mux.HandleFunc("GET /api/keys", s.listKey)
	mux.HandleFunc("GET /api/keys/{id}", s.getKey)
	mux.HandleFunc("PUT /api/keys/{id}", s.updateKey)
	mux.HandleFunc("DELETE /api/keys/{id}", s.deleteKey)
	mux.HandleFunc("PATCH /api/keys/{id}/status", s.transitionKey)
}

type createKeyRequest struct {
	Key        string `json:"key"`
	Owner      string `json:"owner"`
	Scope      string `json:"scope"`
	TTLSeconds int    `json:"ttl_seconds"`
}

func (s *Server) createKey(w http.ResponseWriter, r *http.Request) {
	var req createKeyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateKey(model.Key{Key: req.Key, Owner: req.Owner, Scope: req.Scope, TTLSeconds: req.TTLSeconds})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listKey(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.KeyFilter{
		Owner:  r.URL.Query().Get("owner"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListKeys(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetKey(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateKeyRequest struct {
	Key        string `json:"key"`
	Owner      string `json:"owner"`
	Scope      string `json:"scope"`
	TTLSeconds int    `json:"ttl_seconds"`
}

func (s *Server) updateKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateKeyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateKey(id, model.Key{Key: req.Key, Owner: req.Owner, Scope: req.Scope, TTLSeconds: req.TTLSeconds})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteKey(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionKeyRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionKeyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionKey(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
