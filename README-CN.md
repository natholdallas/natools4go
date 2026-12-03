<div align="center">

# 🧰 natools4go

**务实、泛型优先的 Go 工具箱** —— 为构建生产级服务备齐常用组件，覆盖
**Fiber v3**、**GORM**、**Viper** 以及标准库。

![Go Version](https://img.shields.io/badge/Go-%3E%3D1.25-00ADD8?logo=go&logoColor=white)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/natholdallas/natools4go)](https://goreportcard.com/report/github.com/natholdallas/natools4go)

简体中文 · [English](README.md)

</div>

---

## 安装

```bash
go get -u github.com/natholdallas/natools4go
```

要求 **Go 1.25+**。这是一个纯库模块：没有 `main`，没有生成代码，也没有 mock。
按需导入具体包即可。

---

## 特性速览

| 特性 | 所在包 |
| :--- | :--- |
| 泛型、链式 GORM 查询构建器 | `orms.Query[T]` |
| 开箱即用的泛型模型 | `orms.IDModel[T]`、`Model[T]`、`SoftModel[T]` |
| Fiber 请求绑定 + 自动校验 | `fext.BodyVarser[T]` 等 |
| 统一的 JSON 错误信封 | `fext.Fail` + `fext.ErrorHandler` |
| 仅接受 HMAC 的 JWT 工具与中间件 | `fext.JWTware`、`GenToken`、`ParseToken` |
| 类型化配置读取与热重载 | `vipers` |
| 可读且自动脱敏的校验错误 | `va.Struct`、`va.Errors` |
| Argon2id 密码哈希 | `pwd` |
| 有界并发与 panic 恢复 | `concur.Pool` |
| 零依赖的通用工具包 | `slice`、`strs`、`rands`、`jsons` 等 |

---

## 包总览

| 包 | 说明 | 核心 API |
| :--- | :--- | :--- |
| `ask` | 交互式命令行输入 | `Read[T]`、`Line`、`ReadPassword`、`Confirm` |
| `concur` | Goroutine 工具、有界协程池、panic 恢复 | `Go`、`Run`、`NewPool`、`SetPanicHandler` |
| `constraints` | 泛型类型约束 | `Signed`、`Unsigned`、`Integer`、`Float` |
| `dbg` | 通过共享 logger 输出调试信息 | `JSON`、`Struct`、`Err`、`File` |
| `fext` | Fiber v3 绑定、错误、JWT、缓存、恢复、监听 | `BodyVarser[T]`、`Fail`、`JWTware`、`Recover`、`Listen` |
| `flags` | 条件式 CLI 入口 | `Run`、`RunE` |
| `flow` | 三元表达式、零值兜底、错误包装与 fail-fast | `If`、`IfFn`、`Coalesce`、`Wrap`、`Must`、`MustMap` |
| `jsons` | JSON 编解码与嵌套 map 遍历 | `Marshal`、`Unmarshal[T]`、`GetOK`、`Set` |
| `maths` | 整数数学工具 | `DivCeil`、`Digits` |
| `narder` | 全工具包共享的轻量分级日志 | `Info`、`Warn`、`Error`、`SetPrinter` |
| `orms` | GORM 模型、查询、分页、DDL 同步 | `Query[T]`、`Paginate`、`SyncTablesSoft/Hard` |
| `pwd` | Argon2id 密码哈希 | `Hash`、`MustHash`、`Verify`、`IsHashed` |
| `rands` | CSPRNG 字符串、随机选择、分配、洗牌 | `Crypto`、`Hex`、`Pick`、`Distribute` |
| `slice` | 泛型切片工具 | `Map`、`Filter`、`ForEach`、`Defu` |
| `strs` | 字符常量、包裹、格式化与解析 | `Wrap`、`Trim*`、`FormatInt`、`ParseIntE` |
| `structs` | 基于 `mapstructure` 的 map/struct 转换 | `Map`、`To[T]`、`ToE[T]`、`Vo[T]` |
| `va` | 带脱敏信息的校验器封装 | `Struct`、`Errors`、`Var` |
| `vipers` | 类型化 Viper 读取与热重载 | `Get[T]`、`Watch`、`RegisterUpdateHandler` |

---

## 快速开始

### Fiber + GORM 的 HTTP 服务

```go
package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/natholdallas/natools4go/fext"
	"github.com/natholdallas/natools4go/orms"
)

type User struct {
	orms.IDModel[uint]
	Name string `json:"name" validate:"required"`
}

type CreateUser struct {
	Name string `json:"name" validate:"required"`
}

func main() {
	db := orms.MustNew(orms.MustDialector("sqlite", "", "app.db", ""))
	orms.MustAutoMigrate(db, &User{})

	app := fiber.New(fiber.Config{ErrorHandler: fext.ErrorHandler})

	app.Post("/users", func(c fiber.Ctx) error {
		body, err := fext.BodyVarser[CreateUser](c) // 绑定 + 校验
		if err != nil {
			return &fext.Fail{Status: fiber.StatusBadRequest, Message: "invalid body", System: err}
		}
		user := User{Name: body.Name}
		if err := orms.Create(db, &user); err != nil {
			return err
		}
		return fext.JSON(c, fiber.StatusCreated, user)
	})

	_ = fext.Listen(app, ":8080")
}
```

`fext.ErrorHandler` 会把返回的 `*fext.Fail`、`*fiber.Error` 或普通 error 统一
渲染成 JSON。5xx 响应不会回显内部错误文本，而是记录到日志。

### 类型化、链式查询

```go
type User struct {
	orms.SoftModel[uint]
	Email string
	Age   int
}

users, err := orms.QE[User](db).
	Where("age > ?", 18).
	Order("age desc").
	Limit(20).
	Find()
// => ([]User, error)

user, err := orms.QE[User](db).
	Where("email = ?", "a@example.com").
	First()
// => (User, error)
```

`Q[T]` 创建不带模型的包装器，`QE[T]` 将 `T` 设为模型，`QM[T, M]` 从模型 `M`
读取到 `T`，`QT[T](db, table)` 指定表名。链式方法与 GORM 对齐；终结方法返回
`(T, error)` 或 `([]T, error)`。所有 `I` 前缀方法（`IFirst`、`IFind`、
`IPaginate` 等）会忽略错误并返回零值。

### 分页与排序

```go
page, tx := orms.Paginate[User](
	orms.QE[User](db).Where("active = ?", true),
	orms.Pagination{Page: 2, Size: 20},
)
if tx.Error != nil {
	return tx.Error
}
// page.Total、page.Page、page.Content

// 用户可控排序：非法列会被拒绝或跳过
sorter := orms.Sorter{Column: "created_at", Desc: true}
if sorter.Valid() {
	db = db.Scopes(&sorter)
}
```

`Pagination.Scope` 在副本上修正非法页码和大小，不会修改请求结构体。
`Sorter.Valid` 只接受裸标识符，避免排序字段注入。

### JWT 鉴权

```go
app.Use(fext.JWTware("my-secret")) // 保护后续所有路由

token, err := fext.GenToken("user-42", "my-secret") // 默认 30 天
claims, err := fext.ParseToken(token, "my-secret")  // 仅 HS256/384/512
```

空密钥会在构造时直接 panic；解析只接受 HMAC 算法，并要求存在过期时间。

需要分组管理密钥并读取当前用户时：

```go
auth := fext.NewJWT("my-secret")
app.Use(auth.Middleware)

app.Get("/me", func(c fiber.Ctx) error {
	claims := auth.Claims(c) // 未认证时返回 nil
	if claims == nil {
		return fiber.ErrUnauthorized
	}
	return fext.JSON(c, fiber.StatusOK, claims)
})
```

### 配置热重载

```go
if err := vipers.Config("config", "./config", "toml"); err != nil {
	panic(err)
}

vipers.Watch(func(e fsnotify.Event) {
	log.Println("config changed:", e.Name)
})

port := vipers.Int("server.port", 8080) // 类型化 + 默认值
debug := vipers.Bool("server.debug", false)
timeout := vipers.Duration("server.timeout", 30*time.Second)
```

`Watch` 只安装一次监听器；后续处理器通过 `RegisterUpdateHandler` 注册，并按注册
顺序执行。

### 可读的校验错误

```go
type SignUp struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8"`
	Age      int    `validate:"gte=18"`
}

err := va.Struct(SignUp{Email: "x", Password: "hunter2", Age: 16})
// [Email:x]:[required]
// [Password:***]:[min-8]
// [Age:16]:[gte-18]
```

敏感字段名（`password`、`secret`、`token`、`apikey`、`salt`、`dsn` 等）的值
一律脱敏为 `***`。如果需要完全不包含值的、便于 JSON 序列化的结果，使用
`va.Errors`，它返回 `[]FieldError{{Field, Tag, Param}}`。

`Struct`、`Errors` 与 `MustStruct` 支持可选的 struct tag 名：
`va.Struct(config, "cfg")` 会用该 tag 的值代替 Go 字段名，配置错误因此直接
指向文件键名（`[smtp.tls:bogus]:[oneof-…]`）。脱敏依据上报后的名字判断；
字段缺少该 tag 时仍用 Go 字段名。

除内置 tag 外，`required_unless_oneof=Field v1 v2` 表示：除非被引用字段的值
是列出的任一值，否则当前字段必填；内置的 `required_unless` 只接受“字段 值”
成对参数。

---

## 各包详解

### `orms` —— GORM 封装

- **连接。** `orms.DSN(driver, name, user, pass, host, port)` 支持
  MySQL/MariaDB、PostgreSQL、SQL Server、ClickHouse 和 SQLite。
  `orms.Dialector(driver, dsn, name, query, prepare...)` 返回对应的 GORM
  dialector；`prepare=true` 会先创建数据库。
  `orms.New` / `orms.MustNew` 使用合理的连接池默认值
  （最大空闲 10、最大打开 100、生命周期 30m）。SQLite 固定为单连接，避免并发写
  触发 `SQLITE_BUSY`。
- **迁移。** `orms.AutoMigrate(db, models...)` 建表；MySQL/MariaDB 会附加
  `InnoDB` 与 `utf8mb4_bin` 选项。
- **表结构对齐。** `SyncTablesSoft` 补充缺失列，并保留数据库中多余的列（移到
  末尾并按名称排序）。`SyncTablesHard` 还会删除结构体中已不存在的列。列定义保持
  数据库创建时的样子，只改变顺序、新增和删除。顺序已一致时不执行任何 DDL。
  MySQL/MariaDB 用一条 `ALTER TABLE` 重排；SQLite 与 ClickHouse 根据自身 DDL
  重建；PostgreSQL 与 SQL Server 在事务中重建并恢复索引、约束、外键和触发器。
- **危险操作。** `Delete[T](tx, conds...)` 拒绝非纯数字字符串条件，因为 GORM
  会把裸字符串当作原生 SQL（例如 `"1 or 1=1"`）。主键删除用
  `DeleteByID[T](tx, id)`；其他条件用 `DeleteWhere[T](tx, query, args...)`，
  条件必须由开发者编写。`ResetTables` 按结构体顺序删除并重建表；`Reset` 删除并
  重建整个数据库（SQLite 为空操作）。
- **JSON 列。** `orms.List[T]` 与 `orms.Dict[T]` 实现了 `sql.Scanner`、
  `driver.Valuer` 和 `GormDBDataType`，无需手写 `type:` 标签即可迁移并持久化为
  JSON 列。
- **日志。** `orms.LogPreset(writer, level)` 返回 GORM logger。

### `fext` —— Fiber v3 扩展

- **绑定。** `BodyParser/Varser`、`QueryParser/Varser`、`ParamsParser/Varser`、
  `RestParser/Varser`、`CookieParser/Varser`、`ReqHeaderParser/Varser` 以及
  `FormData`。`Varser` 变体在绑定后调用 `va.Struct` 校验；绑定结构体可以实现
  `Initializer` 做绑定后初始化。
- **错误。** `fext.Fail{Status, Code, Message, System}` 是通用错误信封。
  `ErrorHandler` 根据 `*Fail`、`*fiber.Error` 或普通 error 推导状态码，遮蔽 5xx
  消息，并且只在调试模式（`narder.SetDebugMode(true)`）下暴露 `System`。
- **响应。** `JSON`、`Status`、`SendString`、`Cache(seconds)`、
  `GetAuthorization(c, scheme...)`、`Listen` 与 `MustListen`。
- **JWT。** `JWTware`、`GenToken`、`GenTokenWithID`、`ParseToken`、
  `JWTErrorHandler`，以及 `JWT` 管理器（`NewJWT`、`Middleware`、`Claims`）。
  访问令牌保持 `ID == Subject`；刷新令牌可用 `GenTokenWithID` 分离 `jti` 与
  `sub`。

### `concur` —— 并发

```go
concur.Run(func() { taskA() }, func() { taskB() }) // 并发执行并等待

pool := concur.NewPool(4) // 0 表示 runtime.NumCPU()
defer pool.Close()
pool.Submit(job)
pool.Wait()
```

任务中的 panic 会被恢复、通过 `narder` 以 ERROR 级别记录并吞掉，因此后台任务
不会拖垮进程。需要失败即停时，用 `SetPanicHandler` 重新 panic。`Close` 之后再
`Submit` 会 panic 以暴露误用；需要等待完成时先 `Wait` 再 `Close`。

### `vipers` —— 类型化配置

每个读取函数都接受可选默认值：`Get[T]`、`String`、`Bool`、`Int`、`Int32`、
`Int64`、`Uint*`、`Float64`、`Time`、`Duration`、`IntSlice`、`StringSlice`、
`StringMap*` 与 `SizeInBytes`。`Config`/`MustConfig` 加载配置文件；`Watch`
只安装一次 fsnotify 监听；`RegisterUpdateHandler` 追加处理器；`Reload` 在锁内
复制处理器快照后依次调用。`Validate`/`MustValidate` 通过 `va` 校验配置结构体。
可选的 tag 名会让错误指向配置键：`vipers.MustValidate(App, "cfg")` 会以
`invalid configuration:` 开头 panic，并逐条列出 `[键]:[规则]`。

### `pwd` —— 密码哈希

```go
hash, err := pwd.Hash("correct horse battery staple")
ok := pwd.Verify("correct horse battery staple", hash) // true
```

`Hash` 返回 Argon2id PHC 字符串；`IsHashed` 判断是否为该格式；`Verify` 使用
恒定时间比较。CSPRNG 不可用时 `MustHash` 会 panic（绝不把空凭据写入存储），
`TryHash` 则返回 `""`。

### `va` —— 校验

- `Struct` 返回人类可读的多行错误，包含字段名、脱敏后的值和失败的标签。
- `Errors` 返回 `[]FieldError`，从不包含字段值，可直接序列化。
- `Var` 校验单个值；`MustStruct` / `MustVar` 在失败时 panic。

### 通用工具包

- **`slice`** —— `Map`、`Filter`（结果永不为 nil）、`ForEach`，以及全模块通用的
  可选参数辅助函数 `Defu(default, args)`。
- **`strs`** —— 字符常量（`Dot`、`Slash`、`Comma` 等）、`Wrap`、`Unwrap`、
  `ToStart`、`ToEnd`、`TrimStart`、`TrimEnd`、`AnyPrefix`、`AnySuffix`，以及
  尊重目标类型位宽的泛型 `Format*`/`Parse*` 函数。
- **`rands`** —— `Crypto` 及其别名 `Char`、`Hex`、`CryptoDigits`、
  `CryptoPick`、`Pick`、`Distribute`、`DistributeStrict`、`BetweenTime`、
  `FisherYatesShuffle`。`CharFast` 基于 `math/rand/v2`，绝不能用于密钥。
- **`jsons`** —— `Marshal`/`String`（可选美化）、`Unmarshal[T]`、忽略错误的
  `I*` 变体、`Map`，以及不会 panic 的嵌套遍历 `Get`、`GetOK`、`Set`。
- **`maths`** —— `DivCeil`（向上取整，除数为 0 返回 0）与 `Digits`（丢弃符号）。
- **`structs`** —— `Map`、`To[T]`（忽略错误）、`ToE[T]`、`Vo[T]`（先解码再校验）。
- **`dbg`** —— `JSON`、`Struct`、`Err`、`Dump`、`File`；输出经由 `narder`，
  并定位到调用方的 file:line。
- **`narder`** —— `Info`/`Warn`/`Error` 及格式化变体。可通过 `SetOutput`、
  `SetFlags`、`SetLogger` 或 `SetPrinter`（转发到 `slog`、zap、zerolog 等）配置。
  `SetDebugMode` 控制 `fext` 的诊断信息。
- **`ask`** —— `Read[T]`、`Line`、`ReadPassword`（终端不回显，管道输入自动回退）、
  `Confirm`。
- **`flags`** —— `Run(cond, fn)` 与 `RunE(cond, fn, continuer...)`，用于子命令式
  入口。按设计会结束进程；`RunE` 失败时退出码为 1，传入 `continuer=true` 则返回
  错误而不退出。

---

## 设计说明

- **泛型优先，而非反射。** 全面使用类型化包装器；反射只间接出现在
  `encoding/json`、`mapstructure`、validator 和 Viper 中。
- **错误向上返回。** 库不会调用 `log.Fatal` 或 `os.Exit`（`flags.Run`/`RunE`
  是刻意保留的例外）。`Must*` 会 panic，`I*`/`Try*` 返回零值。
- **安全约束。** `orms.Delete` 拒绝注入型条件；`Sorter.Valid` 只允许裸标识符；
  `va` 脱敏凭据；JWT 只接受 HMAC 且必须带过期时间；5xx 响应不回显内部文本。
- **全局状态少而明确。** 共享可变状态只有 `narder`（logger/调试开关）、
  `va`（validator 单例）和 `vipers`（全局 Viper 实例），启动时配置一次即可。

---

## 测试

```bash
go build ./...
go vet ./...
go test ./...             # 单元测试（内存 SQLite）
go test -race -count=1 ./... # 与 CI 一致
```

单元测试只使用标准库 `testing` 与内存 SQLite。MySQL、PostgreSQL、SQL Server
和 ClickHouse 的集成测试通过构建标签隔离，仅在设置对应 DSN 环境变量时运行：

```bash
docker compose -f orms/testdata/docker-compose.yml up -d
export ORMS_MYSQL_DSN=...
go test -tags integration ./orms/ -run 'TestSyncTablesEveryDriver|TestResetEveryDriver' -v
```

---

## 项目结构

```
natools4go/
├── ask/          # 交互式命令行输入
├── concur/       # goroutine、有界协程池、panic 恢复
├── constraints/  # 泛型类型约束
├── dbg/          # 经 narder 输出调试信息
├── fext/         # Fiber v3：绑定、错误、JWT、缓存
├── flags/        # 条件式 CLI 入口
├── flow/         # 三元、零值兜底、错误包装与 fail-fast
├── jsons/        # JSON 编解码与嵌套 map 工具
├── maths/        # 整数数学
├── narder/       # 共享分级 logger
├── orms/         # GORM：模型、查询构建、分页、DDL 同步
├── pwd/          # Argon2id 密码哈希
├── rands/        # 随机字符串、选择、分配、洗牌
├── slice/        # 泛型切片工具
├── strs/         # 字符串工具与字符常量
├── structs/      # mapstructure 转换
├── va/           # validator 封装
└── vipers/       # 类型化 Viper 配置 + 热重载
```

---

## 许可证

[MIT](LICENSE) © natools4go contributors.

[English](README.md)
