package handler

import (
	"net/http"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/httpx"
)

func (s *Server) registerCacheEntryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-entries", s.createCacheEntry)
	mux.HandleFunc("GET /api/cache-entries", s.listCacheEntry)
	mux.HandleFunc("GET /api/cache-entries/{id}", s.getCacheEntry)
	mux.HandleFunc("PUT /api/cache-entries/{id}", s.updateCacheEntry)
	mux.HandleFunc("DELETE /api/cache-entries/{id}", s.deleteCacheEntry)
	mux.HandleFunc("PATCH /api/cache-entries/{id}/status", s.transitionCacheEntry)
}

type createCacheEntryRequest struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	TTLSeconds int    `json:"ttl_seconds"`
	ExpiresAt  int64  `json:"expires_at"`
}

func (s *Server) createCacheEntry(w http.ResponseWriter, r *http.Request) {
	var req createCacheEntryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateCacheEntry(model.CacheEntry{Key: req.Key, Value: req.Value, TTLSeconds: req.TTLSeconds, ExpiresAt: req.ExpiresAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listCacheEntry(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheEntryFilter{
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCacheEntrys(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetCacheEntry(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateCacheEntryRequest struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	TTLSeconds int    `json:"ttl_seconds"`
	ExpiresAt  int64  `json:"expires_at"`
}

func (s *Server) updateCacheEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCacheEntryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateCacheEntry(id, model.CacheEntry{Key: req.Key, Value: req.Value, TTLSeconds: req.TTLSeconds, ExpiresAt: req.ExpiresAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteCacheEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCacheEntry(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionCacheEntryRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionCacheEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionCacheEntryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionCacheEntry(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
