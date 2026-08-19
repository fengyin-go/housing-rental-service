package handler

import (
	"net/http"
	"strconv"

	"rental/internal/model"
	"rental/pkg/httpx"
)

func (s *Server) registerPropertyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/properties", s.createProperty)
	mux.HandleFunc("GET /api/properties", s.listProperties)
	mux.HandleFunc("GET /api/properties/{id}", s.getProperty)
	mux.HandleFunc("PUT /api/properties/{id}", s.updateProperty)
	mux.HandleFunc("PATCH /api/properties/{id}/status", s.changePropertyStatus)
	mux.HandleFunc("DELETE /api/properties/{id}", s.deleteProperty)
}

type propertyRequest struct {
	Title       string  `json:"title"`
	Address     string  `json:"address"`
	Area        float64 `json:"area"`
	MonthlyRent int64   `json:"monthly_rent"`
	Status      string  `json:"status"`
}

func (s *Server) createProperty(w http.ResponseWriter, r *http.Request) {
	var req propertyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateProperty(model.Property{
		Title:       req.Title,
		Address:     req.Address,
		Area:        req.Area,
		MonthlyRent: req.MonthlyRent,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listProperties(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	var maxRent int64
	if v := r.URL.Query().Get("max_rent"); v != "" {
		maxRent, _ = strconv.ParseInt(v, 10, 64)
	}
	filter := model.PropertyFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
		MaxRent: maxRent,
	}
	items, total, err := s.svc.ListProperties(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getProperty(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetProperty(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updateProperty(w http.ResponseWriter, r *http.Request) {
	var req propertyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateProperty(r.PathValue("id"), model.Property{
		Title:       req.Title,
		Address:     req.Address,
		Area:        req.Area,
		MonthlyRent: req.MonthlyRent,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type changeStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) changePropertyStatus(w http.ResponseWriter, r *http.Request) {
	var req changeStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.ChangePropertyStatus(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteProperty(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteProperty(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
