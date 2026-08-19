# Bug Reproduction

## Bug

Two overlapping overdue-batch requests can count and update the same unpaid bill twice.

## Trigger

Run two `BatchMarkOverdue` calls for the same active contract at the same time.

## Error

The target test reports `batch overdue updates = 2, want 1`.
