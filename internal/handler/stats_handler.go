package handler

import (
	"net/http"
	"strconv"

	"rental/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/revenue", s.revenueStats)
	mux.HandleFunc("GET /api/stats/properties", s.propertyStats)
	mux.HandleFunc("GET /api/stats/pending-bills", s.pendingBills)
	mux.HandleFunc("GET /api/stats/expiring-contracts", s.expiringContracts)
	mux.HandleFunc("GET /api/tenants/{id}/bill-summary", s.tenantBillSummary)
}

func (s *Server) revenueStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.RevenueStats(r.URL.Query().Get("period"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) propertyStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.PropertyStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) pendingBills(w http.ResponseWriter, r *http.Request) {
	pending, err := s.svc.PendingBills(r.URL.Query().Get("tenant_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, pending)
}

func (s *Server) expiringContracts(w http.ResponseWriter, r *http.Request) {
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	contracts, err := s.svc.ExpiringContracts(days)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, contracts)
}

func (s *Server) tenantBillSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.svc.TenantBillSummary(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, summary)
}
