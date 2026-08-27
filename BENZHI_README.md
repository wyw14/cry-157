基于 Go 实现的 FeedPellet 项目，一款饲料制粒生产线联控服务，负责粉碎、调质、制粒、冷却、筛分与质量放行的连续运行。

服务使用本地文件保存事件记录，通过 HTTP JSON API 提供运行创建、状态查询、配方管理、设备状态、质量样本与故障事件。

运行环境需要 Go 1.26.2。依赖已保存在 vendor 目录，可离线构建。

```text
go build -mod=vendor ./...
go run -mod=vendor ./cmd/feedpellet -addr 127.0.0.1:21257 -data ./data
```

健康入口为 `/healthz`，业务入口位于 `/api`。
