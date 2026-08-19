# Bug Reproduction

Two concurrent tenant-creation requests using the same phone can both pass the uniqueness check and create separate tenants.

```bash
go test ./internal/service -run '^TestConcurrentTenantCreationKeepsPhoneUnique$' -count=1
```
