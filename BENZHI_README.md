# BENZHI_README

## 项目说明

`pc02-shipmentops-01` 是 PC02 独立自建的 Go 0-1 项目，模拟区域仓发运运营台。系统面向仓内交接场景：门店补货单先建单，包裹到仓后逐件扫描，调度员按路线发起装车，系统生成 manifest、事件流水、操作审计和日报指标。

## 模块关系

- `internal/domain` 定义 shipment、package、event、checkpoint、manifest 和审计模型。
- `internal/store` 提供 JSON snapshot 持久化，支持 shipment、event、checkpoint、manifest、audit 的读写。
- `internal/dispatch` 负责扫描、装车计划、manifest 生成、状态流转和重试策略。
- `internal/app` 组合 store、dispatch、risk、report，提供业务服务层。
- `internal/api` 暴露 HTTP API，并挂载前端构建产物。
- `frontend` 提供运营台页面，构建后由 Go 服务静态托管。

## 固定工具链

- Go: `go version go1.23.12`
- `GOTOOLCHAIN=local`
- `CGO_ENABLED=0`
- Docker 基础镜像：`golang:1.23.12-bookworm`

## 常用验证

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./... -count=1
GOTOOLCHAIN=local CGO_ENABLED=0 go vet ./...
GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
npm --prefix frontend install
npm --prefix frontend run build
```

## 业务约束

未扫描包裹不能直接装车。正常流程必须先将包裹从 `expected` 推进到 `scanned`，然后调度装车才能把包裹推进到 `loaded`，并由 manifest 和事件流记录可审计证据。

