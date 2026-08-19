package service

import (
	"sync"
	"testing"

	"rental/internal/model"
)

func TestExportSnapshotIsolatedFromStore(t *testing.T) {
	s := newTestService()
	property := seedProperty(t, s, "快照房源", 300000)
	tenant := seedTenant(t, s, "快照租客", "13800000011")
	contract := seedContract(t, s, property.ID, tenant.ID)
	if _, err := s.ActivateContract(contract.ID); err != nil {
		t.Fatalf("activate contract: %v", err)
	}
	if _, err := s.GenerateBill(contract.ID, "2026-08"); err != nil {
		t.Fatalf("generate bill: %v", err)
	}

	snapshot, err := s.Export()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	snapshot.Properties[0].Title = "被外部改写"
	snapshot.Bills[0].Status = model.BillPaid

	again, err := s.Export()
	if err != nil {
		t.Fatalf("second export: %v", err)
	}
	if again.Properties[0].Title == "被外部改写" {
		t.Fatal("exported property aliases store state")
	}
	if again.Bills[0].Status != model.BillUnpaid {
		t.Fatalf("store bill status = %q, want unpaid", again.Bills[0].Status)
	}
}

func TestConcurrentExportAndUpdatesUseStableSnapshots(t *testing.T) {
	s := newTestService()
	property := seedProperty(t, s, "并发房源", 300000)
	tenant := seedTenant(t, s, "并发租客", "13800000012")
	contract := seedContract(t, s, property.ID, tenant.ID)
	if _, err := s.ActivateContract(contract.ID); err != nil {
		t.Fatalf("activate contract: %v", err)
	}
	if _, err := s.GenerateBill(contract.ID, "2026-08"); err != nil {
		t.Fatalf("generate bill: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 30; j++ {
				snapshot, err := s.Export()
				if err != nil {
					t.Errorf("export: %v", err)
					return
				}
				snapshot.Properties[0].Title = "worker"
				snapshot.Bills[0].Status = model.BillPaid
				if i%3 == 0 {
					p, err := s.GetProperty(property.ID)
					if err != nil {
						t.Errorf("get property: %v", err)
						return
					}
					p.Area = float64(j + 1)
					if _, err := s.UpdateProperty(property.ID, *p); err != nil {
						t.Errorf("update property: %v", err)
						return
					}
				}
			}
		}(i)
	}
	wg.Wait()

	final, err := s.Export()
	if err != nil {
		t.Fatalf("final export: %v", err)
	}
	if len(final.Properties) != 1 || len(final.Bills) != 1 {
		t.Fatalf("snapshot sizes = %d/%d, want 1/1", len(final.Properties), len(final.Bills))
	}
	if final.Bills[0].Status != model.BillUnpaid {
		t.Fatalf("final bill status = %q, want unpaid", final.Bills[0].Status)
	}
}
