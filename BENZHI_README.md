# blasius-cf：基于 Go 实现的平板层流边界层核算 Web 服务与 CLI

blasius-cf 通过 Blasius 自相似解计算平板层流边界层的局部摩擦系数、边界层厚度、位移厚度、动量厚度及全板平均阻力系数，通过常驻 HTTP API（POST /api/local、POST /api/plate）和 CLI 子命令对外提供流体力学工程核算能力。

## What it does

- Computes local c_f = 0.664 / sqrt(Re_x) and delta = 5x / sqrt(Re_x).
- Enforces the pinned Blasius ratio delta*/theta = 2.5911.
- Computes the whole-plate average C_F = 1.328 / sqrt(Re_L).
- Refuses laminar results when Re_L exceeds the transition threshold.

## How to run

```
go run . serve                        # resident HTTP API on :8080
go run . local -config example/plate-1m.json
go run . plate -config example/plate-0.5m.json
```

## Build

```
go build ./...
go test ./...
```

Module targets Go 1.21.
