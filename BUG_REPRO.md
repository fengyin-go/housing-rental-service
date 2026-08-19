# Bug Reproduction

Two concurrent bill-generation calls for one active contract and period can both pass the duplicate check and create separate bills.

```bash
go test ./internal/service -run '^TestConcurrentBillGenerationKeepsOnePeriod$' -count=1
```
