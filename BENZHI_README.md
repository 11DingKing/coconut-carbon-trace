# BENZHI_README

## 项目说明

- 项目：11DingKing/coconut-carbon-trace
- 项目用途：斯里兰卡椰壳跨境加工与超级电容器生产追溯服务，覆盖原料批次接收、炭化/活化计划、质量放行、批次装配、出货签收、异常处置和审计。每个生产对象都带有设施、版本和时间边界，便于在真实制造流程中恢复和追踪状态。
- Go 工具链：`golang:1.23`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-74-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-74-arm64 linux/arm64
docker run -it benzhi-task-74-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-74-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test ./internal/retry -run '^TestTask002CancellationStopsRetryDelay$' -count=1`
2. 预期退出码 0：`go test ./...`
3. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`
