# Rangine Go 骨架开发约定

- `main.go` 嵌入配置，设置版本和发布标识，启动 HTTP 时初始化 SQLite、公共 DAO 和各模块 Provider，最后调用 `RunConsole()`。
- 公共 HTTP 接口、Home 示例的中间件和控制台命令都归 `app/common`，由同一个 Provider 注册。新业务模块在 `app/<module>/provider.go` 中基于 `/api` 注册模块名和接口版本。升级接口时保留仍有调用方的版本。
- 静态资源放在 `asset/static/` 下。HTML 示例位于 `asset/static/index.html`，图片归入 `asset/static/img/`。站点图标放在 `asset/static/img/favicon.png`，由 `asset/embed.go` 嵌入。根路由 `GET /favicon.ico` 在 `app/common/provider.go` 注册，由 `Home.Fav` 返回 PNG；请求 `text/plain` 时返回同一图标的 Base64。
- HTTP 控制器位于 `app/<module>/http/controller`，嵌入 `controller.Abstract`，负责解析请求和映射响应。业务规则放在本模块的 `logic`，从请求传递 context 到公共服务和 DAO。每个公共服务在 `common/service/<name>` 独占一个包。
- 使用 `SKELETON_` 前缀配置应用。数据库和文件日志共用 `SKELETON_ROOT_PATH`，均使用框架的 `default` 通道。
- 表名使用 `ims_` 前缀。先改 SQLite 开发库，同步维护 `database/schema.sql` 和 `database/gen-model.yaml`，再运行框架的 `make:model` 生成 `common/entity` 和 `common/dao`，生成文件随代码提交。
- 在 `common/accessor` 声明 JSON 值类型和标签，在生成配置中声明字段序列化方式。新增命名设置时同步更新 `SettingValueOption` 和 `common/service/setting` 的名称到类型映射。
- debug 使用现有开发表，release 启动时对已注册的实体执行 `AutoMigrate`。需要转换历史数据时，在 `common/migrate` 实现 `Version()`、`Upgrade()`，并在启动流程显式接入。现有接口没有自动执行器。
