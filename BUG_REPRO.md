# Bug Reproduction

Two concurrent payment submissions for one bill can both pass the duplicate check and create separate payment records.

```bash
go test ./internal/service -run '^TestConcurrentPaymentCreatesOneRecord$' -count=1
```
