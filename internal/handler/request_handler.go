package handler

import (
	"net/http"

	"idempotencyservice/internal/model"
	"idempotencyservice/pkg/httpx"
)

func (s *Server) registerRequestRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/requests", s.createRequest)
	mux.HandleFunc("GET /api/requests", s.listRequest)
	mux.HandleFunc("GET /api/requests/{id}", s.getRequest)
	mux.HandleFunc("DELETE /api/requests/{id}", s.deleteRequest)
}

type createRequestRequest struct {
	KeyID        string `json:"key_id"`
	Method       string `json:"method"`
	Path         string `json:"path"`
	PayloadHash  string `json:"payload_hash"`
	ResponseCode int    `json:"response_code"`
	Timestamp    int64  `json:"timestamp"`
}

func (s *Server) createRequest(w http.ResponseWriter, r *http.Request) {
	var req createRequestRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateRequest(model.Request{KeyID: req.KeyID, Method: req.Method, Path: req.Path, PayloadHash: req.PayloadHash, ResponseCode: req.ResponseCode, Timestamp: req.Timestamp})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listRequest(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RequestFilter{
		KeyId:  r.URL.Query().Get("key_id"),
		Method: r.URL.Query().Get("method"),
	}
	items, total, err := s.svc.ListRequests(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRequest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetRequest(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteRequest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteRequest(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
