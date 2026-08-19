package handler

import (
	"net/http"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerBillRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/bills", s.generateBill)
	mux.HandleFunc("GET /api/bills", s.listBills)
	mux.HandleFunc("GET /api/bills/{id}", s.getBill)
	mux.HandleFunc("POST /api/bills/{id}/pay", s.markBillPaid)
	mux.HandleFunc("POST /api/bills/{id}/overdue", s.markBillOverdue)
	mux.HandleFunc("DELETE /api/bills/{id}", s.deleteBill)
}

type generateBillRequest struct {
	ContractID string `json:"contract_id"`
	Period     string `json:"period"`
}

func (s *Server) generateBill(w http.ResponseWriter, r *http.Request) {
	var req generateBillRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.GenerateBill(req.ContractID, req.Period)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, b)
}

func (s *Server) listBills(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BillFilter{
		Status:     r.URL.Query().Get("status"),
		TenantID:   r.URL.Query().Get("tenant_id"),
		ContractID: r.URL.Query().Get("contract_id"),
		Period:     r.URL.Query().Get("period"),
	}
	items, total, err := s.svc.ListBills(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBill(w http.ResponseWriter, r *http.Request) {
	b, err := s.svc.GetBill(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

type payBillRequest struct {
	Method string `json:"method"`
}

func (s *Server) markBillPaid(w http.ResponseWriter, r *http.Request) {
	var req payBillRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.PayBill(r.PathValue("id"), req.Method)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) markBillOverdue(w http.ResponseWriter, r *http.Request) {
	b, err := s.svc.MarkBillOverdue(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) deleteBill(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteBill(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
