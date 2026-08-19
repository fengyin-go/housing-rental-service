package model

import "testing"

func TestPropertyValidate(t *testing.T) {
	cases := []struct {
		name    string
		prop    Property
		wantErr bool
	}{
		{"正常", Property{Title: "A", Address: "B", Area: 80, MonthlyRent: 100, Status: PropertyVacant}, false},
		{"缺标题", Property{Title: " ", Address: "B", Area: 80, MonthlyRent: 100}, true},
		{"缺地址", Property{Title: "A", Address: " ", Area: 80, MonthlyRent: 100}, true},
		{"面积为零", Property{Title: "A", Address: "B", Area: 0, MonthlyRent: 100}, true},
		{"租金为负", Property{Title: "A", Address: "B", Area: 80, MonthlyRent: -1}, true},
		{"状态非法", Property{Title: "A", Address: "B", Area: 80, MonthlyRent: 100, Status: "bogus"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.prop.Validate()
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestTenantValidate(t *testing.T) {
	cases := []struct {
		name    string
		tenant  Tenant
		wantErr bool
	}{
		{"正常", Tenant{Name: "张三", Phone: "13800000001", IDCard: "110101199001011234"}, false},
		{"缺姓名", Tenant{Name: " ", Phone: "13800000001", IDCard: "123456"}, true},
		{"电话非法", Tenant{Name: "张三", Phone: "abc", IDCard: "123456"}, true},
		{"证件过短", Tenant{Name: "张三", Phone: "13800000001", IDCard: "123"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.tenant.Validate()
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestContractValidate(t *testing.T) {
	base := Contract{PropertyID: "p", TenantID: "t", StartDate: "2026-01-01", EndDate: "2026-12-31", MonthlyRent: 100}
	cases := []struct {
		name    string
		modify  func(*Contract)
		wantErr bool
	}{
		{"正常", func(c *Contract) {}, false},
		{"缺房源", func(c *Contract) { c.PropertyID = "" }, true},
		{"缺租客", func(c *Contract) { c.TenantID = "" }, true},
		{"日期格式错误", func(c *Contract) { c.StartDate = "2026/01/01" }, true},
		{"结束早于开始", func(c *Contract) { c.StartDate = "2026-12-31"; c.EndDate = "2026-01-01" }, true},
		{"租金为零", func(c *Contract) { c.MonthlyRent = 0 }, true},
		{"押金为负", func(c *Contract) { c.Deposit = -1 }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.modify(&c)
			err := c.Validate()
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestBillValidate(t *testing.T) {
	base := Bill{ContractID: "c", TenantID: "t", Period: "2026-08", Amount: 100}
	cases := []struct {
		name    string
		modify  func(*Bill)
		wantErr bool
	}{
		{"正常", func(b *Bill) {}, false},
		{"缺合同", func(b *Bill) { b.ContractID = "" }, true},
		{"账期格式错误", func(b *Bill) { b.Period = "2026-8" }, true},
		{"金额为零", func(b *Bill) { b.Amount = 0 }, true},
		{"状态非法", func(b *Bill) { b.Status = "bogus" }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := base
			tc.modify(&b)
			err := b.Validate()
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestStateMachines(t *testing.T) {
	// 合同
	if !CanTransitionContract(ContractDraft, ContractActive) {
		t.Fatal("draft -> active should be allowed")
	}
	if CanTransitionContract(ContractActive, ContractDraft) {
		t.Fatal("active -> draft should be forbidden")
	}
	if CanTransitionContract(ContractExpired, ContractActive) {
		t.Fatal("expired -> active should be forbidden")
	}

	// 账单
	if !CanTransitionBill(BillUnpaid, BillOverdue) {
		t.Fatal("unpaid -> overdue should be allowed")
	}
	if CanTransitionBill(BillPaid, BillUnpaid) || CanTransitionBill(BillOverdue, BillPaid) {
		t.Fatal("terminal bill transitions should be forbidden")
	}

	// 报修
	if !CanTransitionRepair(RepairPending, RepairProcessing) || !CanTransitionRepair(RepairProcessing, RepairResolved) {
		t.Fatal("repair transitions should be allowed")
	}
	if CanTransitionRepair(RepairPending, RepairResolved) {
		t.Fatal("pending -> resolved should be forbidden")
	}
}
