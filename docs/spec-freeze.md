# FOUNDATION 规格冻结表：斯里兰卡椰壳活性炭超级电容器追溯

批次：sri-lanka-coconut-supercap-20260823
项目形态：backend
来源：从零创建；目标公开命名空间 11DingKing

## 业务边界

系统服务于椰壳入厂、炭化、活化、研磨、浆料配制、涂布、芯包、注液、检测、入库和超级电容器出货追溯。公开路径互相依赖：生产计划驱动原料批次分配与工艺步骤；质量检验决定批次放行；放行批次才能装配、入库和出货；异常处理会暂停批次并触发审计与重试。系统不实现电商、库存后台、报表看板或通用预约。

## 持久化与 migration

使用 SQLite 真实连接与 SQL，启动时执行版本化 migrations。核心表至少包括 users、sessions、facilities、production_plans、material_lots、process_runs、quality_checks、supercapacitor_batches、shipments、audit_events、idempotency_keys、worker_jobs；外键、唯一约束、状态索引和时间字段均在 migrations 中定义。升级采用 schema_migrations 版本号，重复启动幂等；历史冲突阻断并返回错误。

## 事务与状态

跨实体事务覆盖计划激活+批次分配、工艺步骤完成+质量样本、质量放行+库存预留、出货确认+审计。状态机包含 draft→scheduled→running→quality_hold→released→shipped/closed，非法转换拒绝。事务失败回滚所有写入；乐观版本号和条件更新解决并发领取与重复操作。

## 身份、权限与错误

实现登录、服务端可撤销会话、退出撤销、过期检查和请求级 context。角色为 operator、quality_engineer、logistics_manager、auditor，分别拥有生产、质量、物流和审计动作。HTTP 统一 JSON 错误含稳定码、消息、request_id；错误链使用 errors.Is/As，middleware 做请求 ID、日志和 panic recovery。

## worker、恢复与可观测性

后台 worker 消费 worker_jobs，支持 context 取消、有限重试、指数退避、永久失败记录和优雅停止。审计事件记录操作者、对象、动作、结果与请求关联。重启后从 SQLite 恢复未完成工艺、出货和 worker 作业；健康检查只验证进程，readyz 验证数据库与 migration。

## HTTP 与 API

提供 /healthz、/readyz、/v1/login、/v1/logout、/v1/plans、/v1/lots、/v1/process-runs、/v1/quality-checks、/v1/batches、/v1/shipments、/v1/audit。支持分页、过滤、排序、幂等键和 If-Match 版本冲突返回。

## 测试与规模门禁

生产 Go ≥5000 物理行、≥30 生产文件、≥10 个真实 package；测试 Go ≥1500 物理行。测试覆盖值对象/状态机、service 跨实体事务与回滚、真实 SQLite migration、HTTP 契约与鉴权、并发版本冲突、重启恢复、worker 重试/取消、分页过滤排序、时间边界、批量部分失败与错误链。命令固定为 go test ./... -count=1、go test -race ./... -count=1、go vet ./...、go build ./...、measure_project.go -enforce。

## Docker 与运行

根目录 Dockerfile 使用当前 go.mod 声明的 Go 版本，真实复制 go.mod/go.sum 与源码，构建 ./cmd/server，默认入口 /app/server。实际构建并启动容器，验证 /healthz 和 /readyz，记录退出码与关键输出。当前 Apple Silicon 仅验证 linux/arm64，未验证架构明确记录。

## 未来出题容量（只规划正确边界，不设计 Bug）

1. 登录会话过期与撤销；2. 角色权限矩阵；3. 计划激活事务；4. 计划版本冲突；5. 原料批次接收入库；6. 批次唯一追溯码；7. 炭化炉资源占用；8. 炭化温度窗口；9. 活化步骤顺序；10. 研磨设备并发领取；11. 浆料配方校验；12. 涂布铝箔长度配额；13. 烘干工艺完成；14. 芯包装配状态；15. 注液重量边界；16. 质量样本采集；17. 质量不合格挂起；18. 质量放行事务；19. 批次释放幂等；20. 仓位预留；21. 出货创建；22. 出货状态推进；23. 司机/车辆资源冲突；24. 出货重试退避；25. 异常登记与处理；26. 审计写入与关联请求；27. 批量质量判定部分失败；28. 分页过滤组合查询；29. 重启恢复未完成作业；30. context 取消下的 worker 停止；31. 错误链与冲突映射；32. 时间时区截止边界；33. 跨实体租户隔离；34. 快照校验与恢复；35. 通知去重；36. 运营摘要聚合。

## 禁止题材筛查

椰壳碳化与超级电容器制造追溯不是电商、库存后台、报表看板、预约、CRM、工单客服或桌面工具；产品边界是生产质量与物流状态，不以禁区中的核心目标为产品。

