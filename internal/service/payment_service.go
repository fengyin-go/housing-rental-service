package service

import (
	"sort"

	"rental/internal/model"
)

func (s *Service) GetPayment(id string) (*model.Payment, error) {
	return s.store.GetPayment(id)
}

func (s *Service) ListPayments(filter model.PaymentFilter, page, size int) ([]*model.Payment, int, error) {
	all := s.store.ListPayments()
	matched := make([]*model.Payment, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].PaidAt.After(matched[j].PaidAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Payment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// PaymentMethodStat 单种缴费方式统计。
type PaymentMethodStat struct {
	Method string `json:"method"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"` // 单位分
}

// PaymentStats 缴费方式统计。
func (s *Service) PaymentStats() ([]*PaymentMethodStat, error) {
	payments := s.store.ListPayments()
	agg := map[string]*PaymentMethodStat{}
	for _, p := range payments {
		stat, ok := agg[p.Method]
		if !ok {
			stat = &PaymentMethodStat{Method: p.Method}
			agg[p.Method] = stat
		}
		stat.Count++
		stat.Amount += p.Amount
	}
	stats := make([]*PaymentMethodStat, 0, len(agg))
	for _, stat := range agg {
		stats = append(stats, stat)
	}
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Amount > stats[j].Amount
	})
	return stats, nil
}
