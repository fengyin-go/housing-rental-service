package store

import (
	"time"

	"rental/internal/model"
)

func cloneProperty(in *model.Property) *model.Property {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func cloneTenant(in *model.Tenant) *model.Tenant {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func cloneContract(in *model.Contract) *model.Contract {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func cloneBill(in *model.Bill) *model.Bill {
	if in == nil {
		return nil
	}
	out := *in
	if in.PaidAt != nil {
		paidAt := *in.PaidAt
		out.PaidAt = &paidAt
	}
	return &out
}

func cloneRepair(in *model.Repair) *model.Repair {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func clonePayment(in *model.Payment) *model.Payment {
	if in == nil {
		return nil
	}
	out := *in
	if !in.PaidAt.IsZero() {
		out.PaidAt = time.Time(in.PaidAt)
	}
	return &out
}
