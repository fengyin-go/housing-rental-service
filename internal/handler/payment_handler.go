package handler

import (
	"net/http"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerPaymentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/payments", s.listPayments)
	mux.HandleFunc("GET /api/payments/{id}", s.getPayment)
	mux.HandleFunc("GET /api/stats/payments", s.paymentStats)
}

func (s *Server) listPayments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PaymentFilter{
		Method:   r.URL.Query().Get("method"),
		TenantID: r.URL.Query().Get("tenant_id"),
	}
	items, total, err := s.svc.ListPayments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPayment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) paymentStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.PaymentStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
