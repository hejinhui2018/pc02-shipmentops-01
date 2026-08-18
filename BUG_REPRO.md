# BUG_REPRO

## Bug baseline

Bug ID: `pc02-shipmentops-unscanned-dispatch-001`

业务规则要求包裹必须先扫描到仓，才能进入装车 manifest。当前 baseline 中，`internal/dispatch/planner.go` 的装车计划会把 `expected` 包裹视为可装车，导致未扫描包裹也能被 `Dispatch` 更新为 `loaded`。

## 专项复现命令

```bash
SHIPMENTOPS_BUG_REPRO=1 go test ./internal/dispatch -run TestDispatchRejectsUnscannedPackage -count=1
```

## 预期红灯

在 Bug baseline 上执行专项命令时，测试会发现 `PKG-EXPECTED-001` 未扫描仍被成功装车，输出类似：

```text
expected dispatch to reject unscanned package, got loaded=[PKG-EXPECTED-001] status=dispatched
```

## Gold 绿灯

Gold 修复要求 `BuildPlan` 只接受 `PackageScanned` 包裹。修复后，同一专项命令应通过；普通全量命令也应通过：

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./... -count=1
GOTOOLCHAIN=local CGO_ENABLED=0 go vet ./...
GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

