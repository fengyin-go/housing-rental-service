package service

import (
	"sync"
	"testing"

	"rental/internal/model"
)

func TestConcurrentBillGenerationKeepsOnePeriod(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "账单并发房源 101", 300000)
	tenant := seedTenant(t, s, "账单租客", "13800000021")
	c := seedContract(t, s, p.ID, tenant.ID)
	if _, err := s.ActivateContract(c.ID); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _ = s.GenerateBill(c.ID, "2026-09")
		}()
	}
	close(start)
	wg.Wait()

	_, total, err := s.ListBills(model.BillFilter{ContractID: c.ID, Period: "2026-09"}, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("bills for one contract period = %d, want 1", total)
	}
}

func TestConcurrentBatchMarkOverdueCountsOneWinner(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "逾期并发房源 101", 300000)
	tenant := seedTenant(t, s, "逾期租客", "13800000031")
	c := seedContract(t, s, p.ID, tenant.ID)
	if _, err := s.ActivateContract(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GenerateBill(c.ID, "2026-10"); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	results := make(chan int, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			count, err := s.BatchMarkOverdue(c.ID)
			if err != nil {
				t.Error(err)
				return
			}
			results <- count
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	total := 0
	for count := range results {
		total += count
	}
	if total != 1 {
		t.Fatalf("batch overdue updates = %d, want 1", total)
	}
}

// TestListFilters 覆盖各实体列表的多条件筛选。
func TestListFilters(t *testing.T) {
	s := newTestService()

	p1 := seedProperty(t, s, "阳光小区 101", 300000)
	p2 := seedProperty(t, s, "海景公寓 301", 800000)
	t1 := seedTenant(t, s, "张三", "13800000001")
	t2 := seedTenant(t, s, "李四", "13800000002")

	c1 := seedContract(t, s, p1.ID, t1.ID)
	c2 := seedContract(t, s, p2.ID, t2.ID)
	s.ActivateContract(c1.ID)
	s.ActivateContract(c2.ID)

	b1, _ := s.GenerateBill(c1.ID, "2026-08")
	b2, _ := s.GenerateBill(c2.ID, "2026-08")
	s.PayBill(b1.ID, "cash")
	s.MarkBillOverdue(b2.ID)

	s.CreateRepair(model.Repair{PropertyID: p1.ID, TenantID: t1.ID, Title: "水管漏水"})
	s.CreateRepair(model.Repair{PropertyID: p2.ID, TenantID: t2.ID, Title: "空调故障"})

	// 合同按房源筛选
	_, total, _ := s.ListContracts(model.ContractFilter{PropertyID: p1.ID}, 1, 10)
	if total != 1 {
		t.Fatalf("contract filter total = %d, want 1", total)
	}

	// 合同按状态筛选
	_, total, _ = s.ListContracts(model.ContractFilter{Status: model.ContractActive}, 1, 10)
	if total != 2 {
		t.Fatalf("active contract total = %d, want 2", total)
	}

	// 账单按状态筛选
	_, total, _ = s.ListBills(model.BillFilter{Status: model.BillOverdue}, 1, 10)
	if total != 1 {
		t.Fatalf("overdue bill total = %d, want 1", total)
	}

	// 账单按租客筛选
	_, total, _ = s.ListBills(model.BillFilter{TenantID: t1.ID}, 1, 10)
	if total != 1 {
		t.Fatalf("tenant bill total = %d, want 1", total)
	}

	// 报修按房源筛选
	_, total, _ = s.ListRepairs(model.RepairFilter{PropertyID: p1.ID}, 1, 10)
	if total != 1 {
		t.Fatalf("repair filter total = %d, want 1", total)
	}

	// 缴费记录按方式筛选
	_, total, _ = s.ListPayments(model.PaymentFilter{Method: "cash"}, 1, 10)
	if total != 1 {
		t.Fatalf("cash payment total = %d, want 1", total)
	}

	// 分页截断
	items, total, _ := s.ListProperties(model.PropertyFilter{}, 1, 1)
	if total != 2 || len(items) != 1 {
		t.Fatalf("page total = %d len = %d", total, len(items))
	}
}

// TestConflictScenarios 覆盖唯一性冲突与跨实体校验。
func TestConflictScenarios(t *testing.T) {
	s := newTestService()

	seedProperty(t, s, "阳光小区 101", 300000)
	seedTenant(t, s, "张三", "13800000001")

	// 房源标题冲突
	if _, err := s.CreateProperty(model.Property{Title: "阳光小区 101", Address: "别处", Area: 60, MonthlyRent: 200000}); err == nil {
		t.Fatal("expected conflict on duplicate property title")
	}

	// 租客电话冲突
	if _, err := s.CreateTenant(model.Tenant{Name: "李四", Phone: "13800000001", IDCard: "123456789"}); err == nil {
		t.Fatal("expected conflict on duplicate tenant phone")
	}
}

// TestContractOccupancyGuard 覆盖房源占用互斥逻辑。
func TestContractOccupancyGuard(t *testing.T) {
	s := newTestService()
	p := seedProperty(t, s, "阳光小区 101", 300000)
	t1 := seedTenant(t, s, "张三", "13800000001")
	t2 := seedTenant(t, s, "李四", "13800000002")

	c1 := seedContract(t, s, p.ID, t1.ID)
	s.ActivateContract(c1.ID)

	// 第二份合同指向同一房源，激活时应被占用互斥拦截
	c2 := seedContract(t, s, p.ID, t2.ID)
	if _, err := s.ActivateContract(c2.ID); !model.IsValidationError(err) {
		t.Fatalf("expected ValidationError for occupied property, got %v", err)
	}

	// 终止第一份后，第二份可激活
	s.TerminateContract(c1.ID)
	if _, err := s.ActivateContract(c2.ID); err != nil {
		t.Fatalf("ActivateContract after terminate: %v", err)
	}
}

// TestUpdateConflicts 覆盖更新时的唯一性冲突。
func TestUpdateConflicts(t *testing.T) {
	s := newTestService()
	p1 := seedProperty(t, s, "阳光小区 101", 300000)
	seedProperty(t, s, "阳光小区 102", 300000)
	seedTenant(t, s, "张三", "13800000001")
	seedTenant(t, s, "李四", "13800000002")

	// 将第一个房源标题改为第二个的标题 → 冲突
	if _, err := s.UpdateProperty(p1.ID, model.Property{Title: "阳光小区 102", Address: "x", Area: 60, MonthlyRent: 100, Status: model.PropertyVacant}); err == nil {
		t.Fatal("expected conflict on duplicate title during update")
	}
}
