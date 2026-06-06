# 插件化执行系统

这是一个使用 Go 实现的轻量级插件化执行系统。项目通过统一插件接口和插件管理器，将主程序执行流程与具体插件逻辑解耦，支持插件注册、启用/禁用、优先级排序、单插件执行、批量执行、配置热加载和执行超时控制。

## 功能特性

- 统一插件接口：所有插件实现同一套 `Plugin` 接口。
- 插件管理：支持插件注册、启用、禁用和插件信息查看。
- 优先级执行：通过 `priority` 控制插件执行顺序。
- 单插件执行：支持按插件名称执行指定插件。
- 批量执行：支持按优先级执行所有启用插件。
- 配置热加载：运行时修改 `plugins.json`，无需重启即可更新插件状态。
- 超时控制：每个插件可配置独立的 `timeout_ms`。
- 并发安全：插件管理器内部使用 `sync.RWMutex` 保护状态。

## 目录结构

```text
ly/
├── core/
│   ├── config.go          # 配置读取与热加载
│   ├── manager.go         # 插件管理器
│   └── plugin.go          # 插件接口定义
├── plugins/
│   ├── sensitiveFilter.go # 敏感词过滤插件
│   ├── uppercase.go       # 大写转换插件
│   └── validator.go       # 输入校验插件
├── plugins.json           # 插件运行配置
├── main.go                # 示例入口
├── go.mod
└── README.md
```

## 核心设计

系统主要分为三层：

```text
main.go
  ↓
core.Manager
  ↓
plugins.Plugin
```

主程序只依赖 `core.Plugin` 接口，不直接依赖具体插件实现。插件管理器负责维护插件列表、读取配置、筛选启用插件、按优先级排序并控制执行超时。具体业务逻辑由 `plugins/` 目录下的插件实现。

## 插件接口

```go
type Plugin interface {
	Name() string
	Version() string
	Priority() int
	Run(data map[string]interface{}) (map[string]interface{}, error)
}
```

| 方法 | 说明 |
| --- | --- |
| `Name()` | 返回插件唯一名称 |
| `Version()` | 返回插件版本 |
| `Priority()` | 返回插件默认优先级 |
| `Run()` | 执行插件逻辑 |

## 插件管理器

`core.Manager` 提供以下能力：

| 方法 | 说明 |
| --- | --- |
| `Register(p Plugin)` | 注册插件 |
| `Enable(name)` | 启用插件 |
| `Disable(name)` | 禁用插件 |
| `ApplyConfig(config)` | 应用配置文件 |
| `List()` | 查看插件列表 |
| `Run(ctx, name, data)` | 执行单个插件 |
| `RunAll(ctx, data)` | 执行所有启用插件 |

执行插件时，管理器会先复制当前启用插件列表，再释放读锁执行插件，避免插件执行时间较长时一直占用锁。

## 已实现插件

### validator

输入校验插件，用于检查 `text` 字段是否存在且不为空。

### uppercase

大写转换插件，将输入数据中的 `text` 字段转换为大写。

### sensitive_filter

敏感词过滤插件，将指定敏感词替换为 `***`。

## 配置文件

插件配置位于 `plugins.json`：

```json
{
  "plugins": [
    {
      "name": "validator",
      "enabled": true,
      "priority": 10,
      "timeout_ms": 1000
    },
    {
      "name": "uppercase",
      "enabled": true,
      "priority": 20,
      "timeout_ms": 1000
    },
    {
      "name": "sensitive_filter",
      "enabled": true,
      "priority": 30,
      "timeout_ms": 1000
    }
  ]
}
```

| 字段 | 说明 |
| --- | --- |
| `name` | 插件名称，需要与插件 `Name()` 返回值一致 |
| `enabled` | 是否启用插件 |
| `priority` | 执行优先级，数字越小越先执行 |
| `timeout_ms` | 单个插件执行超时时间，单位毫秒 |

## 热加载

项目实现的是配置热加载，而不是 Go 源码热替换。

程序启动后会开启后台 goroutine：

```go
go core.WatchConfig(ctx, configPath, time.Second, manager.ApplyConfig)
```

`WatchConfig` 每隔 1 秒检查一次 `plugins.json` 的修改时间。如果文件发生变化，就重新解析 JSON，并调用 `manager.ApplyConfig` 更新插件配置。

运行中可以直接修改：

- 插件启用或禁用状态
- 插件执行优先级
- 插件超时时间

保存 `plugins.json` 后，程序会在下一次轮询时应用新配置。

## 超时控制

每个插件执行时都会被 `context.WithTimeout` 包裹：

```go
pluginCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
```

如果插件执行超过 `timeout_ms`，主流程会返回超时错误，避免一直阻塞。

注意：当前接口没有把 `context.Context` 传入插件内部，因此超时控制可以让调用方及时返回，但不能强制终止已经运行中的 goroutine。如果要进一步增强，可以将接口改成：

```go
Run(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error)
```

这样插件内部可以主动监听 `ctx.Done()` 并及时退出。

## 使用方式

### 运行项目

```bash
go run .
```

示例输出：

```text
loaded plugins:
- validator version=1.0.0 priority=10 timeout=1000ms enabled=true
- uppercase version=1.0.0 priority=20 timeout=1000ms enabled=true
- sensitive_filter version=1.0.0 priority=30 timeout=1000ms enabled=true
run all result:
map[text:HELLO *** PLUGIN SYSTEM]
```

### 编译

```bash
go build -o plugin-system.exe .
```

Windows 运行：

```bash
plugin-system.exe
```

## 如何新增插件

在 `plugins/` 目录下新增文件，实现 `core.Plugin` 接口。

```go
package plugins

type MyPlugin struct{}

func NewMyPlugin() *MyPlugin {
	return &MyPlugin{}
}

func (p *MyPlugin) Name() string {
	return "my_plugin"
}

func (p *MyPlugin) Version() string {
	return "1.0.0"
}

func (p *MyPlugin) Priority() int {
	return 40
}

func (p *MyPlugin) Run(data map[string]interface{}) (map[string]interface{}, error) {
	data["my_plugin"] = "done"
	return data, nil
}
```

然后在 `main.go` 中注册：

```go
must(manager.Register(plugins.NewMyPlugin()))
```

并在 `plugins.json` 中添加配置。

## 设计取舍

- 没有使用 Go 原生 `plugin` 包，因为它对平台和构建方式有要求，Windows 环境支持不理想。
- 本项目将热加载定义为运行时热加载插件配置，适合展示工程设计能力，也更容易稳定运行。
- 插件通过接口注册，主程序不关心插件内部实现，新增插件只需要实现接口并注册。
- 插件执行前复制启用插件列表，避免在执行慢插件时长期持有锁。

## 完成情况

- 已完成插件接口定义
- 已完成插件注册与管理
- 已完成插件启用与禁用
- 已完成插件元信息展示
- 已完成单插件执行
- 已完成全部插件按优先级执行
- 已完成配置热加载
- 已完成插件执行超时控制
- 已完成示例插件
