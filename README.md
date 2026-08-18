# pc02-shipmentops-01

`pc02-shipmentops-01` 是一个自建的发运运营台示例项目，用于管理门店补货、包裹扫描、装车派车、异常登记、事件导入、检查点持久化和日报输出。

项目使用 Go 标准库实现后端服务，前端使用无依赖 Node 构建脚本生成静态控制台页面。运行时数据保存在 JSON snapshot 文件中，方便在 Docker 和本地测试之间复现。

## 快速运行

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./... -count=1
GOTOOLCHAIN=local CGO_ENABLED=0 go vet ./...
GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
npm --prefix frontend install
npm --prefix frontend run build
go run ./cmd/shipmentops -seed -listen :8090
```

## 业务链

1. API 或 seed 输入创建 shipment，并落入 JSON snapshot。
2. 扫描事件将 package 从 expected 推进到 scanned，并写入事件流和操作审计。
3. dispatch planner 生成装车计划，engine 更新包裹状态、shipment 状态和 manifest。
4. report/dashboard 从持久化状态生成指标、日报和前端控制台数据。

