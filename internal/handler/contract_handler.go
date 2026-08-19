package handler

import (
	"net/http"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerContractRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contracts", s.createContract)
	mux.HandleFunc("GET /api/contracts", s.listContracts)
	mux.HandleFunc("GET /api/contracts/{id}", s.getContract)
	mux.HandleFunc("POST /api/contracts/{id}/activate", s.activateContract)
	mux.HandleFunc("POST /api/contracts/{id}/terminate", s.terminateContract)
	mux.HandleFunc("POST /api/contracts/{id}/expire", s.expireContract)
	mux.HandleFunc("DELETE /api/contracts/{id}", s.deleteContract)
}

type contractRequest struct {
	PropertyID  string `json:"property_id"`
	TenantID    string `json:"tenant_id"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	MonthlyRent int64  `json:"monthly_rent"`
	Deposit     int64  `json:"deposit"`
}

func (s *Server) createContract(w http.ResponseWriter, r *http.Request) {
	var req contractRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateContract(model.Contract{
		PropertyID:  req.PropertyID,
		TenantID:    req.TenantID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		MonthlyRent: req.MonthlyRent,
		Deposit:     req.Deposit,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listContracts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ContractFilter{
		Status:     r.URL.Query().Get("status"),
		PropertyID: r.URL.Query().Get("property_id"),
		TenantID:   r.URL.Query().Get("tenant_id"),
	}
	items, total, err := s.svc.ListContracts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getContract(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) activateContract(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.ActivateContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) terminateContract(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.TerminateContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) expireContract(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.ExpireContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteContract(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteContract(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
