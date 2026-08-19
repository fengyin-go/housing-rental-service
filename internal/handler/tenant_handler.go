package handler

import (
	"net/http"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerTenantRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tenants", s.createTenant)
	mux.HandleFunc("GET /api/tenants", s.listTenants)
	mux.HandleFunc("GET /api/tenants/{id}", s.getTenant)
	mux.HandleFunc("PUT /api/tenants/{id}", s.updateTenant)
	mux.HandleFunc("DELETE /api/tenants/{id}", s.deleteTenant)
}

type tenantRequest struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	IDCard string `json:"id_card"`
}

func (s *Server) createTenant(w http.ResponseWriter, r *http.Request) {
	var req tenantRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateTenant(model.Tenant{Name: req.Name, Phone: req.Phone, IDCard: req.IDCard})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listTenants(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TenantFilter{Keyword: r.URL.Query().Get("keyword")}
	items, total, err := s.svc.ListTenants(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTenant(w http.ResponseWriter, r *http.Request) {
	t, err := s.svc.GetTenant(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) updateTenant(w http.ResponseWriter, r *http.Request) {
	var req tenantRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.UpdateTenant(r.PathValue("id"), model.Tenant{Name: req.Name, Phone: req.Phone, IDCard: req.IDCard})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteTenant(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteTenant(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
