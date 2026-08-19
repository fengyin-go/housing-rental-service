package handler

import (
	"net/http"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerRepairRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/repairs", s.createRepair)
	mux.HandleFunc("GET /api/repairs", s.listRepairs)
	mux.HandleFunc("GET /api/repairs/{id}", s.getRepair)
	mux.HandleFunc("PATCH /api/repairs/{id}/status", s.transitionRepair)
	mux.HandleFunc("DELETE /api/repairs/{id}", s.deleteRepair)
}

type repairRequest struct {
	PropertyID  string `json:"property_id"`
	TenantID    string `json:"tenant_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (s *Server) createRepair(w http.ResponseWriter, r *http.Request) {
	var req repairRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	repair, err := s.svc.CreateRepair(model.Repair{
		PropertyID:  req.PropertyID,
		TenantID:    req.TenantID,
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, repair)
}

func (s *Server) listRepairs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RepairFilter{
		Status:     r.URL.Query().Get("status"),
		PropertyID: r.URL.Query().Get("property_id"),
		TenantID:   r.URL.Query().Get("tenant_id"),
	}
	items, total, err := s.svc.ListRepairs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRepair(w http.ResponseWriter, r *http.Request) {
	repair, err := s.svc.GetRepair(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, repair)
}

type transitionRepairRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionRepair(w http.ResponseWriter, r *http.Request) {
	var req transitionRepairRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	repair, err := s.svc.TransitionRepair(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, repair)
}

func (s *Server) deleteRepair(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRepair(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
