# VesselFlow 港口船舶进出港与引航调度平台

VesselFlow 面向港口生产调度场景，覆盖船舶申报、泊位计划、靠离泊记录、
引航作业报告、拖轮派发与确认、气象窗口限制、在港容量配额和审计留痕，
所有数据以 JSON 文件持久化在本地数据目录，无外部数据库依赖。

## 构建

```sh
go build ./...
```

## 运行

```sh
go run ./cmd/vesselflow -addr :8080 -data ./data -seed
```

首次运行加 `-seed` 会在空数据目录中写入演示港区、泊位、引航员和船舶数据。
服务启动后访问：

- 总览首页 http://localhost:8080/
- 船舶控制台 http://localhost:8080/ships
- 泊位控制台 http://localhost:8080/berths
- 引航控制台 http://localhost:8080/pilotage
- 审计控制台 http://localhost:8080/audit

## API

服务同时暴露 `/api/*` JSON 接口，包括船舶注册与状态、泊位计划与靠离泊、
引航作业与报告、拖轮任务、气象窗口、配额与审计流水等资源。

## 测试与静态检查

```sh
go test ./...
go vet ./...
```
