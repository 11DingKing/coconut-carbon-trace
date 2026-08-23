# Coconut Carbon Trace

斯里兰卡椰壳跨境加工与超级电容器生产追溯服务，覆盖原料批次接收、炭化/活化计划、质量放行、批次装配、出货签收、异常处置和审计。每个生产对象都带有设施、版本和时间边界，便于在真实制造流程中恢复和追踪状态。

## Run

`GOTOOLCHAIN=local go run ./cmd/server`

The service exposes `/healthz`, `/readyz`, `/v1/login`, `/v1/plans`, `/v1/requests`, `/v1/dispatches` and `/v1/incidents`.

The SQLite database is created and migrated on startup. A production coordinator can activate a carbonisation plan and approve material requests; a logistics operator advances shipments; a quality auditor reads immutable audit events. Existing table names remain intentionally generic so the same workflow can model facilities, lots, process runs and shipments without a dashboard-only product.

## Verify

`go test ./... -count=1`

`go test -race ./... -count=1`

`go vet ./...`

`go build ./...`
