# Bug Reproduction

## Bug

Payment and overdue transitions can both succeed for the same unpaid bill.

## Trigger

Submit `PayBill` and `MarkBillOverdue` concurrently for one bill.

## Error

The target test reports `pay/overdue successes = 2, want 1`.
