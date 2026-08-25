package handler

import (
	"net/http"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/httpx"
)

func (s *Server) registerCleanupJobRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cleanup-jobs", s.createCleanupJob)
	mux.HandleFunc("GET /api/cleanup-jobs", s.listCleanupJob)
	mux.HandleFunc("GET /api/cleanup-jobs/{id}", s.getCleanupJob)
	mux.HandleFunc("PUT /api/cleanup-jobs/{id}", s.updateCleanupJob)
	mux.HandleFunc("DELETE /api/cleanup-jobs/{id}", s.deleteCleanupJob)
	mux.HandleFunc("PATCH /api/cleanup-jobs/{id}/status", s.transitionCleanupJob)
}

type createCleanupJobRequest struct {
	Name      string `json:"name"`
	Target    string `json:"target"`
	BatchSize int    `json:"batch_size"`
	LastRunAt int64  `json:"last_run_at"`
}

func (s *Server) createCleanupJob(w http.ResponseWriter, r *http.Request) {
	var req createCleanupJobRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateCleanupJob(model.CleanupJob{Name: req.Name, Target: req.Target, BatchSize: req.BatchSize, LastRunAt: req.LastRunAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listCleanupJob(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CleanupJobFilter{
		Target: r.URL.Query().Get("target"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCleanupJobs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCleanupJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetCleanupJob(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateCleanupJobRequest struct {
	Name      string `json:"name"`
	Target    string `json:"target"`
	BatchSize int    `json:"batch_size"`
	LastRunAt int64  `json:"last_run_at"`
}

func (s *Server) updateCleanupJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCleanupJobRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateCleanupJob(id, model.CleanupJob{Name: req.Name, Target: req.Target, BatchSize: req.BatchSize, LastRunAt: req.LastRunAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteCleanupJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCleanupJob(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionCleanupJobRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionCleanupJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionCleanupJobRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionCleanupJob(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
