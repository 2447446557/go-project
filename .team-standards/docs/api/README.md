# OpenAPI 契约存放

> 状态：**已建立（机制）**，spec 文件按服务填充。

## 规则

- 每个后端服务一个目录：`docs/api/<service-name>/openapi.yaml`。
- **OpenAPI spec 是接口契约的唯一事实来源**（见 `docs/dev-standards/api-contract.md` 第 1 节）。
- 前端 / 设备端客户端代码从 spec 生成，生成产物提交进各自仓库，禁止手写同步。
- spec 变更走 PR：先改 spec → 两端确认 → 改实现代码（契约先行）。

## 目录规划

```
docs/api/
├── README.md            ← 本文件
└── <service-name>/
    ├── openapi.yaml     ← 契约源文件
    └── (生成物不入本目录，放各端仓库)
```

## 待定项

- 生成工具选型（前端 `openapi-typescript` / 设备端 `oapi-codegen` 等）→ 定后写 ADR。
- 多服务场景的契约聚合 / 变更通知机制 → 定后写 ADR。
