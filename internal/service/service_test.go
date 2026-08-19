package service

import (
	"testing"
	"time"

	"rental/internal/config"
	"rental/internal/model"
	"rental/internal/store"
	"rental/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func seedProperty(t *testing.T, s *Service, title string, rent int64) *model.Property {
	t.Helper()
	p, err := s.CreateProperty(model.Property{Title: title, Address: "测试路 1 号", Area: 80, MonthlyRent: rent})
	if err != nil {
		t.Fatalf("CreateProperty: %v", err)
	}
	return p
}

func seedTenant(t *testing.T, s *Service, name, phone string) *model.Tenant {
	t.Helper()
	tenant, err := s.CreateTenant(model.Tenant{Name: name, Phone: phone, IDCard: "110101199001011234"})
	if err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	return tenant
}

func seedContract(t *testing.T, s *Service, propertyID, tenantID string) *model.Contract {
	t.Helper()
	c, err := s.CreateContract(model.Contract{
		PropertyID:  propertyID,
		TenantID:    tenantID,
		StartDate:   "2026-08-01",
		EndDate:     "2027-07-31",
		MonthlyRent: 300000,
		Deposit:     300000,
	})
	if err != nil {
		t.Fatalf("CreateContract: %v", err)
	}
	return c
}

func TestPropertyService(t *testing.T) {
	s := newTestService()

	p := seedProperty(t, s, "阳光小区 101", 300000)

	got, err := s.GetProperty(p.ID)
	if err != nil {
		t.Fatalf("GetProperty: %v", err)
	}
	if got.Status != model.PropertyVacant {
		t.Fatalf("default status = %q, want vacant", got.Status)
	}

	// 校验：面积为 0
	if _, err := s.CreateProperty(model.Property{Title: "x", Address: "y", Area: 0, MonthlyRent: 1}); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %v", err)
	}

	// 筛选
	seedProperty(t, s, "阳光小区 102", 500000)
	seedProperty(t, s, "海景公寓 301", 800000)
	_, total, _ := s.ListProperties(model.PropertyFilter{Keyword: "阳光"}, 1, 10)
	if total != 2 {
		t.Fatalf("keyword total = %d, want 2", total)
	}
	_, total, _ = s.ListProperties(model.PropertyFilter{MaxRent: 400000}, 1, 10)
	if total != 1 {
		t.Fatalf("max_rent total = %d, want 1", total)
	}

	// 更新
	updated, err := s.UpdateProperty(p.ID, model.Property{Title: "阳光小区 101", Address: "新地址", Area: 90, MonthlyRent: 350000, Status: model.PropertyVacant})
	if err != nil {
		t.Fatalf("UpdateProperty: %v", err)
	}
	if updated.Area != 90 {
		t.Fatalf("area = %v, want 90", updated.Area)
	}

	// 状态变更
	changed, err := s.ChangePropertyStatus(p.ID, model.PropertyOffline)
	if err != nil {
		t.Fatalf("ChangePropertyStatus: %v", err)
	}
	if changed.Status != model.PropertyOffline {
		t.Fatalf("status = %q, want offline", changed.Status)
	}
	if _, err := s.ChangePropertyStatus(p.ID, "bogus"); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %v", err)
	}

	if err := s.DeleteProperty(p.ID); err != nil {
		t.Fatalf("DeleteProperty: %v", err)
	}
}

func TestTenantService(t *testing.T) {
	s := newTestService()

	tenant := seedTenant(t, s, "张三", "13800000001")

	// 电话格式校验
	if _, err := s.CreateTenant(model.Tenant{Name: "李四", Phone: "abc", IDCard: "123456789"}); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %v", err)
	}

	// 同电话冲突
	if _, err := s.CreateTenant(model.Tenant{Name: "王五", Phone: "13800000001", IDCard: "123456789"}); err == nil {
		t.Fatal("expected conflict on duplicate phone")
	}

	_, total, _ := s.ListTenants(model.TenantFilter{Keyword: "张"}, 1, 10)
	if total != 1 {
		t.Fatalf("filter total = %d, want 1", total)
	}

	updated, err := s.UpdateTenant(tenant.ID, model.Tenant{Name: "张三", Phone: "13800000002", IDCard: "110101199001011234"})
	if err != nil {
		t.Fatalf("UpdateTenant: %v", err)
	}
	if updated.Phone != "13800000002" {
		t.Fatalf("phone = %q, want updated", updated.Phone)
	}

	if err := s.DeleteTenant(tenant.ID); err != nil {
		t.Fatalf("DeleteTenant: %v", err)
	}
}

func TestContractLifecycle(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")

	c := seedContract(t, s, p.ID, tenant.ID)
	if c.Status != model.ContractDraft {
		t.Fatalf("status = %q, want draft", c.Status)
	}

	// 跨实体校验：不存在的房源
	if _, err := s.CreateContract(model.Contract{
		PropertyID: "missing", TenantID: tenant.ID,
		StartDate: "2026-08-01", EndDate: "2027-07-31", MonthlyRent: 300000,
	}); err == nil {
		t.Fatal("expected error for missing property")
	}

	// 激活
	activated, err := s.ActivateContract(c.ID)
	if err != nil {
		t.Fatalf("ActivateContract: %v", err)
	}
	if activated.Status != model.ContractActive {
		t.Fatalf("status = %q, want active", activated.Status)
	}
	// 房源被占用
	prop, _ := s.GetProperty(p.ID)
	if prop.Status != model.PropertyRented {
		t.Fatalf("property status = %q, want rented", prop.Status)
	}

	// 再次激活应失败
	if _, err := s.ActivateContract(c.ID); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError re-activating, got %v", err)
	}

	// 终止
	terminated, err := s.TerminateContract(c.ID)
	if err != nil {
		t.Fatalf("TerminateContract: %v", err)
	}
	if terminated.Status != model.ContractTerminated {
		t.Fatalf("status = %q, want terminated", terminated.Status)
	}
	prop, _ = s.GetProperty(p.ID)
	if prop.Status != model.PropertyVacant {
		t.Fatalf("property status = %q, want vacant", prop.Status)
	}
}

func TestContractExpire(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")
	c := seedContract(t, s, p.ID, tenant.ID)

	if _, err := s.ActivateContract(c.ID); err != nil {
		t.Fatalf("ActivateContract: %v", err)
	}

	expired, err := s.ExpireContract(c.ID)
	if err != nil {
		t.Fatalf("ExpireContract: %v", err)
	}
	if expired.Status != model.ContractExpired {
		t.Fatalf("status = %q, want expired", expired.Status)
	}
	prop, _ := s.GetProperty(p.ID)
	if prop.Status != model.PropertyVacant {
		t.Fatalf("property status = %q, want vacant", prop.Status)
	}
}

func TestBillService(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")
	c := seedContract(t, s, p.ID, tenant.ID)

	// 未激活合同不可生成账单
	if _, err := s.GenerateBill(c.ID, "2026-08"); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError for draft contract, got %v", err)
	}

	s.ActivateContract(c.ID)

	bill, err := s.GenerateBill(c.ID, "2026-08")
	if err != nil {
		t.Fatalf("GenerateBill: %v", err)
	}
	if bill.Amount != 300000 {
		t.Fatalf("amount = %d, want 300000", bill.Amount)
	}
	if bill.Status != model.BillUnpaid {
		t.Fatalf("status = %q, want unpaid", bill.Status)
	}

	// 重复账期
	if _, err := s.GenerateBill(c.ID, "2026-08"); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError duplicate period, got %v", err)
	}

	// 逾期
	overdue, err := s.MarkBillOverdue(bill.ID)
	if err != nil {
		t.Fatalf("MarkBillOverdue: %v", err)
	}
	if overdue.Status != model.BillOverdue {
		t.Fatalf("status = %q, want overdue", overdue.Status)
	}

	// 逾期后可缴
	paid, err := s.PayBill(bill.ID, "transfer")
	if err != nil {
		t.Fatalf("PayBill: %v", err)
	}
	if paid.Status != model.BillPaid || paid.PaidAt == nil {
		t.Fatalf("status = %q, PaidAt = %v", paid.Status, paid.PaidAt)
	}

	// 已缴后再缴失败
	if _, err := s.PayBill(bill.ID, "transfer"); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError re-paying, got %v", err)
	}
}

func TestRepairService(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")

	r, err := s.CreateRepair(model.Repair{PropertyID: p.ID, TenantID: tenant.ID, Title: "水管漏水", Description: "厨房水管漏水"})
	if err != nil {
		t.Fatalf("CreateRepair: %v", err)
	}
	if r.Status != model.RepairPending {
		t.Fatalf("status = %q, want pending", r.Status)
	}

	// 非法流转 pending -> resolved
	if _, err := s.TransitionRepair(r.ID, model.RepairResolved); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %v", err)
	}

	// pending -> processing -> resolved
	if _, err := s.TransitionRepair(r.ID, model.RepairProcessing); err != nil {
		t.Fatalf("transition processing: %v", err)
	}
	resolved, err := s.TransitionRepair(r.ID, model.RepairResolved)
	if err != nil {
		t.Fatalf("transition resolved: %v", err)
	}
	if resolved.Status != model.RepairResolved {
		t.Fatalf("status = %q, want resolved", resolved.Status)
	}
}

func TestStats(t *testing.T) {
	s := newTestService()
	p1 := seedProperty(t, s, "阳光小区 101", 300000)
	p2 := seedProperty(t, s, "阳光小区 102", 400000)
	t1 := seedTenant(t, s, "张三", "13800000001")
	t2 := seedTenant(t, s, "李四", "13800000002")

	c1 := seedContract(t, s, p1.ID, t1.ID)
	c2 := seedContract(t, s, p2.ID, t2.ID)
	s.ActivateContract(c1.ID)
	s.ActivateContract(c2.ID)

	b1, _ := s.GenerateBill(c1.ID, "2026-08")
	b2, _ := s.GenerateBill(c2.ID, "2026-08")
	s.GenerateBill(c2.ID, "2026-09")

	s.PayBill(b1.ID, "cash")
	s.PayBill(b2.ID, "transfer")

	// 收入统计
	rev, err := s.RevenueStats("2026-08")
	if err != nil {
		t.Fatalf("RevenueStats: %v", err)
	}
	if rev.PaidCount != 2 || rev.PaidAmount != 600000 {
		t.Fatalf("rev = %+v, want count=2 amount=600000", rev)
	}

	// 房源统计
	ps, err := s.PropertyStats()
	if err != nil {
		t.Fatalf("PropertyStats: %v", err)
	}
	if ps.Total != 2 || ps.Rented != 2 || ps.OccupancyRate != 1.0 {
		t.Fatalf("ps = %+v", ps)
	}

	// 待缴账单（2026-09 未缴）
	pending, err := s.PendingBills("")
	if err != nil {
		t.Fatalf("PendingBills: %v", err)
	}
	if len(pending) != 1 || pending[0].Period != "2026-09" {
		t.Fatalf("pending = %+v", pending)
	}
}

func TestPaymentRecordAndStats(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")
	c := seedContract(t, s, p.ID, tenant.ID)
	s.ActivateContract(c.ID)

	bill, _ := s.GenerateBill(c.ID, "2026-08")
	if _, err := s.PayBill(bill.ID, "cash"); err != nil {
		t.Fatalf("PayBill: %v", err)
	}

	payments, total, err := s.ListPayments(model.PaymentFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("ListPayments: %v", err)
	}
	if total != 1 || payments[0].Method != "cash" || payments[0].Amount != 300000 {
		t.Fatalf("payments = %+v", payments)
	}

	// 缴费方式统计
	stats, err := s.PaymentStats()
	if err != nil {
		t.Fatalf("PaymentStats: %v", err)
	}
	if len(stats) != 1 || stats[0].Method != "cash" || stats[0].Count != 1 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestBatchOperations(t *testing.T) {
	s := newTestService()

	results, err := s.BatchCreateTenants([]model.Tenant{
		{Name: "张三", Phone: "13800000001", IDCard: "110101199001011234"},
		{Name: "", Phone: "bad", IDCard: "1"},
		{Name: "李四", Phone: "13800000002", IDCard: "110101199002021234"},
	})
	if err != nil {
		t.Fatalf("BatchCreateTenants: %v", err)
	}
	if len(results) != 3 || results[0].Success != true || results[1].Success != false || results[2].Success != true {
		t.Fatalf("results = %+v", results)
	}

	// 批量逾期
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "王五", "13800000003")
	c := seedContract(t, s, p.ID, tenant.ID)
	s.ActivateContract(c.ID)
	s.GenerateBill(c.ID, "2026-08")
	s.GenerateBill(c.ID, "2026-09")

	count, err := s.BatchMarkOverdue(c.ID)
	if err != nil {
		t.Fatalf("BatchMarkOverdue: %v", err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}

	bills, _, _ := s.ListBills(model.BillFilter{ContractID: c.ID}, 1, 10)
	for _, b := range bills {
		if b.Status != model.BillOverdue {
			t.Fatalf("bill %s status = %q, want overdue", b.ID, b.Status)
		}
	}
}

func TestExportSnapshot(t *testing.T) {
	s := newTestService()
	seedProperty(t, s, "阳光小区 101", 300000)
	seedTenant(t, s, "张三", "13800000001")

	snapshot, err := s.Export()
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if len(snapshot.Properties) != 1 || len(snapshot.Tenants) != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	if snapshot.ExportedAt.IsZero() {
		t.Fatal("expected exported_at")
	}
}

func TestTenantBillSummary(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")
	c := seedContract(t, s, p.ID, tenant.ID)
	s.ActivateContract(c.ID)

	b1, _ := s.GenerateBill(c.ID, "2026-08")
	b2, _ := s.GenerateBill(c.ID, "2026-09")
	s.GenerateBill(c.ID, "2026-10") // 保持未缴

	s.PayBill(b1.ID, "cash")
	s.MarkBillOverdue(b2.ID)
	// b3 保持未缴

	summary, err := s.TenantBillSummary(tenant.ID)
	if err != nil {
		t.Fatalf("TenantBillSummary: %v", err)
	}
	if summary.Total != 3 || summary.PaidCount != 1 || summary.OverdueCount != 1 || summary.UnpaidCount != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	if summary.PaidAmount != 300000 || summary.UnpaidAmount != 600000 {
		t.Fatalf("amounts = %+v", summary)
	}

	// 不存在的租客
	if _, err := s.TenantBillSummary("missing"); err == nil {
		t.Fatal("expected error for missing tenant")
	}
}

func TestExpiringContracts(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	tenant := seedTenant(t, s, "张三", "13800000001")

	// 近期到期
	c1 := seedContract(t, s, p.ID, tenant.ID)
	c1.EndDate = time.Now().AddDate(0, 0, 5).Format("2006-01-02")
	s.store.UpdateContract(c1)
	s.ActivateContract(c1.ID)

	// 远期合同（先创建第二个房源避免占用）
	p2 := seedProperty(t, s, "海景公寓 301", 800000)
	c2 := seedContract(t, s, p2.ID, tenant.ID)
	c2.EndDate = time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	s.store.UpdateContract(c2)
	s.ActivateContract(c2.ID)

	list, err := s.ExpiringContracts(30)
	if err != nil {
		t.Fatalf("ExpiringContracts: %v", err)
	}
	if len(list) != 1 || list[0].ContractID != c1.ID {
		t.Fatalf("list = %+v", list)
	}
	if list[0].DaysLeft < 0 || list[0].DaysLeft > 30 {
		t.Fatalf("days left = %d", list[0].DaysLeft)
	}
}
