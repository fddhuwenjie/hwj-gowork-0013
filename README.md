# 印刷版材周转服务

这是一个用 Go 标准库实现的内存版印刷版材周转服务。服务通过 HTTP JSON 接口管理版材登记、工单关联、上机、下机、清洗验收、报废和可上机版材查询。

## 功能

- 版材登记
- 关联印刷工单
- 上机使用
- 下机并累计印次
- 清洗验收门禁：只有清洗验收合格后才能分配给新工单
- 工单占用保护：同一版材不能同时服务两个进行中工单
- 累计印次只增不减
- 达到最大印次后自动进入待报废状态
- 已报废版材不可恢复使用

## 环境要求

- Go 1.21+（固定环境使用 Go 1.26.5，`GOTOOLCHAIN=local`）
- 无外部依赖，仅使用标准库

## 目录结构

```
.
├── cmd/server/main.go          # 服务入口
├── internal/plate              # 版材领域模型
├── internal/store/memory       # 内存存储
├── internal/service            # 业务逻辑
├── internal/httpapi            # HTTP JSON 接口
├── docs/API.md                 # API 文档
├── docs/容器运行说明.md        # 容器运行说明
├── go.mod
└── README.md
```

仓库中同时包含固定环境文件：`Dockerfile`、`benzhi.Dockerfile`、`.dockerignore`、`build_docker.sh`、`build_benzhi_docker.sh`、`BENZHI_README.md`、`.go-annotation-env.json`。

## 运行

```bash
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `ADDR` 修改。

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## API 概览

详细接口请查看 [docs/API.md](docs/API.md)。

## 容器运行

构建与离线运行说明请查看 [docs/容器运行说明.md](docs/容器运行说明.md)。
