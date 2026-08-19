# Bug Reproduction

Two draft contracts for the same vacant property can be activated concurrently. Both service calls can pass the vacancy check and report success because the in-memory store checks the property and updates it in separate critical sections.

Run:

```bash
go test -race ./internal/service -run '^TestConcurrentContractActivationKeepsSingleOccupancy$' -count=1
```

The test reports two successful activations instead of one.
