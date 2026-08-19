package handler

import (
	"net/http"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerBatchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tenants/batch", s.batchCreateTenants)
	mux.HandleFunc("POST /api/bills/batch-overdue", s.batchMarkOverdue)
	mux.HandleFunc("GET /api/export", s.export)
}

type batchTenantItem struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	IDCard string `json:"id_card"`
}

type batchCreateTenantsRequest struct {
	Tenants []batchTenantItem `json:"tenants"`
}

func (s *Server) batchCreateTenants(w http.ResponseWriter, r *http.Request) {
	var req batchCreateTenantsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if len(req.Tenants) == 0 {
		httpx.BadRequest(w, "租客列表不能为空")
		return
	}
	inputs := make([]model.Tenant, 0, len(req.Tenants))
	for _, item := range req.Tenants {
		inputs = append(inputs, model.Tenant{Name: item.Name, Phone: item.Phone, IDCard: item.IDCard})
	}
	results, err := s.svc.BatchCreateTenants(inputs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, results)
}

type batchMarkOverdueRequest struct {
	ContractID string `json:"contract_id"`
}

func (s *Server) batchMarkOverdue(w http.ResponseWriter, r *http.Request) {
	var req batchMarkOverdueRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchMarkOverdue(req.ContractID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"updated": count})
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.svc.Export()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, snapshot)
}
