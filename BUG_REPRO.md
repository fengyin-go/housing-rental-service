# Bug Reproduction

Two concurrent transitions from pending to processing can both pass the state check and report success.

```bash
go test ./internal/service -run '^TestConcurrentRepairTransitionAcceptsOneWinner$' -count=1
```
