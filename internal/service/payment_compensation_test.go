package service

import (
	"testing"

	"rental/internal/model"
)

func TestInvalidPaymentDoesNotConsumeBill(t *testing.T) {
	s := newTestService()
	property := seedProperty(t, s, "缴费房源", 300000)
	tenant := seedTenant(t, s, "缴费租客", "13800000021")
	contract := seedContract(t, s, property.ID, tenant.ID)
	if _, err := s.ActivateContract(contract.ID); err != nil {
		t.Fatalf("activate contract: %v", err)
	}
	bill, err := s.GenerateBill(contract.ID, "2026-08")
	if err != nil {
		t.Fatalf("generate bill: %v", err)
	}

	if _, err := s.PayBill(bill.ID, "wallet"); !model.IsValidationError(err) {
		t.Fatalf("invalid payment method error = %v, want validation error", err)
	}
	afterReject, err := s.GetBill(bill.ID)
	if err != nil {
		t.Fatalf("get rejected bill: %v", err)
	}
	if afterReject.Status != model.BillUnpaid {
		t.Fatalf("bill status after rejected payment = %q, want unpaid", afterReject.Status)
	}
	if payments, total, err := s.ListPayments(model.PaymentFilter{}, 1, 10); err != nil {
		t.Fatalf("list rejected payments: %v", err)
	} else if total != 0 || len(payments) != 0 {
		t.Fatalf("rejected payment records = %d/%d, want 0/0", total, len(payments))
	}

	if _, err := s.PayBill(bill.ID, model.PaymentMethodTransfer); err != nil {
		t.Fatalf("retry valid payment: %v", err)
	}
	paid, err := s.GetBill(bill.ID)
	if err != nil {
		t.Fatalf("get paid bill: %v", err)
	}
	if paid.Status != model.BillPaid {
		t.Fatalf("bill status after retry = %q, want paid", paid.Status)
	}
	if _, total, err := s.ListPayments(model.PaymentFilter{}, 1, 10); err != nil {
		t.Fatalf("list final payments: %v", err)
	} else if total != 1 {
		t.Fatalf("final payment records = %d, want 1", total)
	}
}
