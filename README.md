# Rangine Go 项目骨架

基于 Rangine Go v2 和 SQLite。开发约定见 [AGENTS.md](AGENTS.md)。需要 Go 1.25.1 或以上版本，开启 CGO 并安装 C 编译器。Windows 可使用 MinGW-w64 的 GCC。

## 启动与验证

```sh
go run . server:start
```

默认以 release 模式监听 `127.0.0.1:8080`。首次启动创建 `runtime/data.db` 和 `ims_setting` 表，日志写入控制台和 `runtime/logs/skeleton.log`。

```sh
curl http://127.0.0.1:8080/api/common/home/health
curl -X PUT http://127.0.0.1:8080/api/example/v1/settings/basic \
  -H 'Content-Type: application/json' -d '{"title":"我的项目"}'
curl http://127.0.0.1:8080/api/example/v1/settings/basic
```

健康检查会实际查询设置表，数据库不可读时返回 503。设置首次写入前，GET 返回 404。PUT 去掉标题两端空白，接受 1 至 80 个字符，输入错误返回 400。写入和后续读取均返回 `{"code":200,"data":{"title":"我的项目"}}`。重复 PUT 更新同一项，重启后仍然可读。

从 [example Provider](app/example/provider.go) 跟踪请求，经 [controller](app/example/http/controller/settings.go) 到 [logic](app/example/logic/settings.go)，再经 [setting 服务](common/service/setting/setting.go) 读写 SQLite。公共模块 [app/common](app/common/provider.go) 的 `/home/index`、`/home/ws` 和 `home:test` 展示路由中间件、WebSocket 和命令注册。

## 配置与构建

| 环境变量 | 默认值 |
| --- | --- |
| SKELETON_ROOT_PATH | runtime |
| SKELETON_ENV | release |
| SKELETON_HOST | 127.0.0.1 |
| SKELETON_PORT | 8080 |
| SKELETON_LOG_FILE_LEVEL | info |
| SKELETON_LOG_CONSOLE_LEVEL | info |

PowerShell 可用 `$env:SKELETON_ROOT_PATH = 'D:\skeleton-data'` 指定数据目录。外部配置通过 `go run . server:start -f config.yaml` 加载。Makefile 的 build、build-osx 和 build-windows 分别面向 Linux amd64、macOS 和 Windows，跨平台编译 SQLite 需要为目标系统设置 C 编译器。debug 模式在 `GET /` 提供版本、发布标识和 Go 运行指标。

```sh
go run . route:list
go run . home:test --name demo
go test ./...
go build -ldflags="-X main.Version=0.1.0 -X main.Release=dev" .
```

## 修改数据库模型

debug 模式使用已有表。在 Linux 或 WSL 中，从项目根目录运行以下命令准备开发库并生成模型（需要 Go、C 编译器和 SQLite CLI）；也可以用 SQLite 客户端打开开发库并执行 [database/schema.sql](database/schema.sql)。

```sh
mkdir -p runtime
sqlite3 runtime/data.db < database/schema.sql
export SKELETON_ENV=debug
go run . make:model --yaml-file database/gen-model.yaml
go test ./...
```

新增或修改列时，先更新开发库，再同步 SQL 和生成配置。设置的 `value` 列由 GORM 按 JSON 序列化，Go 类型位于 [common/accessor](common/accessor/setting_value_option.go)。提交生成的实体和 DAO，新增实体还需加入 release 启动时的 `AutoMigrate` 调用。原生 Windows 上，当前版本的 GORM Gen 会将实体写入 `common/common/entity`，生成的 DAO 也会导入这个路径。Windows 可以直接使用仓库中的生成文件构建、启动和测试。

已有数据的格式转换单独实现版本升级逻辑。`common/migrate` 提供升级接口约定，本示例只在 release 启动时执行表结构同步。
