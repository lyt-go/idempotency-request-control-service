package handler

import (
	"net/http"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/httpx"
)

func (s *Server) registerDedupRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/dedup-rules", s.createDedupRule)
	mux.HandleFunc("GET /api/dedup-rules", s.listDedupRule)
	mux.HandleFunc("GET /api/dedup-rules/{id}", s.getDedupRule)
	mux.HandleFunc("PUT /api/dedup-rules/{id}", s.updateDedupRule)
	mux.HandleFunc("DELETE /api/dedup-rules/{id}", s.deleteDedupRule)
	mux.HandleFunc("PATCH /api/dedup-rules/{id}/status", s.transitionDedupRule)
}

type createDedupRuleRequest struct {
	Name      string `json:"name"`
	Field     string `json:"field"`
	WindowSec int    `json:"window_sec"`
	Method    string `json:"method"`
}

func (s *Server) createDedupRule(w http.ResponseWriter, r *http.Request) {
	var req createDedupRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateDedupRule(model.DedupRule{Name: req.Name, Field: req.Field, WindowSec: req.WindowSec, Method: req.Method})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listDedupRule(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DedupRuleFilter{
		Method: r.URL.Query().Get("method"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListDedupRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDedupRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetDedupRule(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateDedupRuleRequest struct {
	Name      string `json:"name"`
	Field     string `json:"field"`
	WindowSec int    `json:"window_sec"`
	Method    string `json:"method"`
}

func (s *Server) updateDedupRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateDedupRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateDedupRule(id, model.DedupRule{Name: req.Name, Field: req.Field, WindowSec: req.WindowSec, Method: req.Method})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteDedupRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDedupRule(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionDedupRuleRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionDedupRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionDedupRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionDedupRule(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
