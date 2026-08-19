package service

import (
	"sort"
	"strings"
	"time"

	"rental/internal/model"
)

// RevenueStats 租金收入统计。
type RevenueStats struct {
	Period     string `json:"period"`
	PaidCount  int    `json:"paid_count"`
	PaidAmount int64  `json:"paid_amount"` // 单位分
}

// RevenueStats 统计某账期已缴账单的收入。
func (s *Service) RevenueStats(period string) (*RevenueStats, error) {
	bills := s.store.ListBills()
	stats := &RevenueStats{Period: period}
	for _, b := range bills {
		if b.Status != model.BillPaid {
			continue
		}
		if period == "" || b.Period == period {
			stats.PaidCount++
			stats.PaidAmount += b.Amount
		}
	}
	return stats, nil
}

// PropertyStats 房源统计。
type PropertyStats struct {
	Total         int     `json:"total"`
	Rented        int     `json:"rented"`
	Vacant        int     `json:"vacant"`
	Offline       int     `json:"offline"`
	OccupancyRate float64 `json:"occupancy_rate"` // 入住率 = 已租 / (总数-下架)
}

func (s *Service) PropertyStats() (*PropertyStats, error) {
	properties := s.store.ListProperties()
	stats := &PropertyStats{Total: len(properties)}
	for _, p := range properties {
		switch p.Status {
		case model.PropertyRented:
			stats.Rented++
		case model.PropertyVacant:
			stats.Vacant++
		case model.PropertyOffline:
			stats.Offline++
		}
	}
	active := stats.Total - stats.Offline
	if active > 0 {
		stats.OccupancyRate = float64(stats.Rented) / float64(active)
	}
	return stats, nil
}

// PendingBill 待缴/逾期账单项。
type PendingBill struct {
	BillID   string `json:"bill_id"`
	TenantID string `json:"tenant_id"`
	Period   string `json:"period"`
	Amount   int64  `json:"amount"`
	Status   string `json:"status"`
}

// PendingBills 返回未缴与逾期的账单列表（可按租客筛选）。
func (s *Service) PendingBills(tenantID string) ([]*PendingBill, error) {
	bills := s.store.ListBills()
	pending := make([]*PendingBill, 0)
	for _, b := range bills {
		if b.Status != model.BillUnpaid && b.Status != model.BillOverdue {
			continue
		}
		if tenantID != "" && b.TenantID != tenantID {
			continue
		}
		pending = append(pending, &PendingBill{
			BillID:   b.ID,
			TenantID: b.TenantID,
			Period:   b.Period,
			Amount:   b.Amount,
			Status:   b.Status,
		})
	}
	sort.Slice(pending, func(i, j int) bool {
		return strings.Compare(pending[i].Period, pending[j].Period) < 0
	})
	return pending, nil
}

// ExpiringContract 即将到期的合同项。
type ExpiringContract struct {
	ContractID string `json:"contract_id"`
	PropertyID string `json:"property_id"`
	TenantID   string `json:"tenant_id"`
	EndDate    string `json:"end_date"`
	DaysLeft   int    `json:"days_left"`
}

// ExpiringContracts 返回未来 withinDays 天内到期的生效合同，用于续租提醒。
func (s *Service) ExpiringContracts(withinDays int) ([]*ExpiringContract, error) {
	if withinDays <= 0 {
		withinDays = 30
	}
	contracts := s.store.ListContracts()
	today := time.Now().Truncate(24 * time.Hour)
	result := make([]*ExpiringContract, 0)
	for _, c := range contracts {
		if c.Status != model.ContractActive {
			continue
		}
		end, err := time.Parse("2006-01-02", c.EndDate)
		if err != nil {
			continue
		}
		daysLeft := int(end.Sub(today).Hours() / 24)
		if daysLeft < 0 || daysLeft > withinDays {
			continue
		}
		result = append(result, &ExpiringContract{
			ContractID: c.ID,
			PropertyID: c.PropertyID,
			TenantID:   c.TenantID,
			EndDate:    c.EndDate,
			DaysLeft:   daysLeft,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].DaysLeft < result[j].DaysLeft
	})
	return result, nil
}

// TenantBillSummary 租客账单汇总。
type TenantBillSummary struct {
	TenantID     string `json:"tenant_id"`
	Total        int    `json:"total"`
	PaidCount    int    `json:"paid_count"`
	UnpaidCount  int    `json:"unpaid_count"`
	OverdueCount int    `json:"overdue_count"`
	PaidAmount   int64  `json:"paid_amount"`   // 单位分
	UnpaidAmount int64  `json:"unpaid_amount"` // 单位分
}

// TenantBillSummary 统计某租客的账单汇总。
func (s *Service) TenantBillSummary(tenantID string) (*TenantBillSummary, error) {
	if _, err := s.store.GetTenant(tenantID); err != nil {
		return nil, err
	}
	bills := s.store.ListBills()
	summary := &TenantBillSummary{TenantID: tenantID}
	for _, b := range bills {
		if b.TenantID != tenantID {
			continue
		}
		summary.Total++
		switch b.Status {
		case model.BillPaid:
			summary.PaidCount++
			summary.PaidAmount += b.Amount
		case model.BillOverdue:
			summary.OverdueCount++
			summary.UnpaidAmount += b.Amount
		case model.BillUnpaid:
			summary.UnpaidCount++
			summary.UnpaidAmount += b.Amount
		}
	}
	return summary, nil
}
