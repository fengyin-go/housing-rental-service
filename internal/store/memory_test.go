package store

import (
	"errors"
	"testing"

	"rental/internal/model"
)

func TestPropertyStoreCRUDAndUniqueness(t *testing.T) {
	s := NewMemoryStore()

	p := &model.Property{ID: "p1", Title: "阳光小区 A 栋 101", Address: "幸福路 1 号", Area: 80, MonthlyRent: 300000}
	if err := s.CreateProperty(p); err != nil {
		t.Fatalf("CreateProperty: %v", err)
	}

	// 同名冲突
	if err := s.CreateProperty(&model.Property{ID: "p2", Title: "阳光小区 A 栋 101"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	got, err := s.GetProperty("p1")
	if err != nil {
		t.Fatalf("GetProperty: %v", err)
	}
	if got.MonthlyRent != 300000 {
		t.Fatalf("rent = %d, want 300000", got.MonthlyRent)
	}

	if _, err := s.GetProperty("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if list := s.ListProperties(); len(list) != 1 {
		t.Fatalf("ListProperties len = %d, want 1", len(list))
	}

	p.Title = "阳光小区 A 栋 102"
	if err := s.UpdateProperty(p); err != nil {
		t.Fatalf("UpdateProperty: %v", err)
	}

	if err := s.UpdateProperty(&model.Property{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := s.DeleteProperty("p1"); err != nil {
		t.Fatalf("DeleteProperty: %v", err)
	}
	if err := s.DeleteProperty("p1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestTenantStoreCRUDAndUniqueness(t *testing.T) {
	s := NewMemoryStore()

	t1 := &model.Tenant{ID: "t1", Name: "张三", Phone: "13800000001", IDCard: "110101199001011234"}
	if err := s.CreateTenant(t1); err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}

	// 同手机号冲突
	if err := s.CreateTenant(&model.Tenant{ID: "t2", Name: "李四", Phone: "13800000001"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	got, err := s.GetTenant("t1")
	if err != nil {
		t.Fatalf("GetTenant: %v", err)
	}
	if got.Name != "张三" {
		t.Fatalf("name = %q, want 张三", got.Name)
	}

	if list := s.ListTenants(); len(list) != 1 {
		t.Fatalf("ListTenants len = %d, want 1", len(list))
	}

	t1.Name = "张三丰"
	if err := s.UpdateTenant(t1); err != nil {
		t.Fatalf("UpdateTenant: %v", err)
	}

	if err := s.DeleteTenant("t1"); err != nil {
		t.Fatalf("DeleteTenant: %v", err)
	}
}

func TestContractStoreCRUDAndByProperty(t *testing.T) {
	s := NewMemoryStore()

	c1 := &model.Contract{ID: "c1", PropertyID: "p1", TenantID: "t1", Status: model.ContractDraft}
	c2 := &model.Contract{ID: "c2", PropertyID: "p1", TenantID: "t2", Status: model.ContractActive}
	c3 := &model.Contract{ID: "c3", PropertyID: "p2", TenantID: "t3", Status: model.ContractActive}
	for _, c := range []*model.Contract{c1, c2, c3} {
		if err := s.CreateContract(c); err != nil {
			t.Fatalf("CreateContract: %v", err)
		}
	}

	got, err := s.GetContract("c1")
	if err != nil {
		t.Fatalf("GetContract: %v", err)
	}
	if got.Status != model.ContractDraft {
		t.Fatalf("status = %q, want draft", got.Status)
	}

	byProperty := s.ListContractsByProperty("p1")
	if len(byProperty) != 2 {
		t.Fatalf("ListContractsByProperty(p1) len = %d, want 2", len(byProperty))
	}

	if list := s.ListContracts(); len(list) != 3 {
		t.Fatalf("ListContracts len = %d, want 3", len(list))
	}

	c1.Status = model.ContractActive
	if err := s.UpdateContract(c1); err != nil {
		t.Fatalf("UpdateContract: %v", err)
	}

	if err := s.DeleteContract("c1"); err != nil {
		t.Fatalf("DeleteContract: %v", err)
	}
}

func TestBillStoreCRUDAndByContractPeriod(t *testing.T) {
	s := NewMemoryStore()

	b := &model.Bill{ID: "b1", ContractID: "c1", TenantID: "t1", Period: "2026-08", Amount: 300000, Status: model.BillUnpaid}
	if err := s.CreateBill(b); err != nil {
		t.Fatalf("CreateBill: %v", err)
	}

	got, err := s.GetBillByContractPeriod("c1", "2026-08")
	if err != nil {
		t.Fatalf("GetBillByContractPeriod: %v", err)
	}
	if got.Amount != 300000 {
		t.Fatalf("amount = %d, want 300000", got.Amount)
	}

	if _, err := s.GetBillByContractPeriod("c1", "2026-09"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if list := s.ListBills(); len(list) != 1 {
		t.Fatalf("ListBills len = %d, want 1", len(list))
	}

	b.Status = model.BillPaid
	if err := s.UpdateBill(b); err != nil {
		t.Fatalf("UpdateBill: %v", err)
	}

	if err := s.DeleteBill("b1"); err != nil {
		t.Fatalf("DeleteBill: %v", err)
	}
}

func TestRepairStoreCRUD(t *testing.T) {
	s := NewMemoryStore()

	r := &model.Repair{ID: "r1", PropertyID: "p1", TenantID: "t1", Title: "水管漏水", Status: model.RepairPending}
	if err := s.CreateRepair(r); err != nil {
		t.Fatalf("CreateRepair: %v", err)
	}

	got, err := s.GetRepair("r1")
	if err != nil {
		t.Fatalf("GetRepair: %v", err)
	}
	if got.Status != model.RepairPending {
		t.Fatalf("status = %q, want pending", got.Status)
	}

	if _, err := s.GetRepair("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if list := s.ListRepairs(); len(list) != 1 {
		t.Fatalf("ListRepairs len = %d, want 1", len(list))
	}

	r.Status = model.RepairResolved
	if err := s.UpdateRepair(r); err != nil {
		t.Fatalf("UpdateRepair: %v", err)
	}

	if err := s.DeleteRepair("r1"); err != nil {
		t.Fatalf("DeleteRepair: %v", err)
	}
}

func TestPaymentStoreCRUD(t *testing.T) {
	s := NewMemoryStore()

	p := &model.Payment{ID: "p1", BillID: "b1", ContractID: "c1", TenantID: "t1", Amount: 300000, Method: model.PaymentMethodTransfer}
	if err := s.CreatePayment(p); err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}

	got, err := s.GetPayment("p1")
	if err != nil {
		t.Fatalf("GetPayment: %v", err)
	}
	if got.Amount != 300000 {
		t.Fatalf("amount = %d, want 300000", got.Amount)
	}

	if _, err := s.GetPayment("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if list := s.ListPayments(); len(list) != 1 {
		t.Fatalf("ListPayments len = %d, want 1", len(list))
	}

	if err := s.DeletePayment("p1"); err != nil {
		t.Fatalf("DeletePayment: %v", err)
	}
}
