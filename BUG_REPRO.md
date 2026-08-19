# Bug Reproduction

## Bug

Two simultaneous overdue transitions can both succeed for one unpaid bill.

## Trigger

Run two `MarkBillOverdue` calls for the same bill at the same time.

## Error

The target test reports `overdue successes = 2, want 1`.
