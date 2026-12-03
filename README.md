<div align="center">

# 🧰 natools4go

**A pragmatic, generic-first Go toolkit** — batteries included for building
production services with **Fiber v3**, **GORM**, **Viper**, and the standard library.

![Go Version](https://img.shields.io/badge/Go-%3E%3D1.25-00ADD8?logo=go&logoColor=white)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/natholdallas/natools4go)](https://goreportcard.com/report/github.com/natholdallas/natools4go)

[简体中文](README-CN.md) · English

</div>

---

## Installation

```bash
go get -u github.com/natholdallas/natools4go
```

Requires **Go 1.25+**. The module is a pure library: no `main`, no generated
code, no mocks. Import only the packages you need.

---

## Highlights

| Feature | Package |
| :--- | :--- |
| Generic, fluent query builder over GORM | `orms.Query[T]` |
| Ready-made generic models | `orms.IDModel[T]`, `Model[T]`, `SoftModel[T]` |
| Fiber request binding with validation | `fext.BodyVarser[T]` and friends |
| Unified JSON error envelope | `fext.Fail` + `fext.ErrorHandler` |
| HMAC-only JWT helpers and middleware | `fext.JWTware`, `GenToken`, `ParseToken` |
| Typed config access and hot reload | `vipers` |
| Readable, value-redacting validation errors | `va.Struct`, `va.Errors` |
| Argon2id password hashing | `pwd` |
| Bounded concurrency with panic recovery | `concur.Pool` |
| Zero-dependency utility packages | `slice`, `strs`, `rands`, `jsons`, … |

---

## Package Overview

| Package | Description | Key API |
| :--- | :--- | :--- |
| `ask` | Interactive stdin prompts | `Read[T]`, `Line`, `ReadPassword`, `Confirm` |
| `concur` | Goroutine helpers, bounded pool, panic recovery | `Go`, `Run`, `NewPool`, `SetPanicHandler` |
| `constraints` | Generic type constraints | `Signed`, `Unsigned`, `Integer`, `Float` |
| `dbg` | Debug output through the shared logger | `JSON`, `Struct`, `Err`, `File` |
| `fext` | Fiber v3 binding, errors, JWT, cache, recover, listen | `BodyVarser[T]`, `Fail`, `JWTware`, `Recover`, `Listen` |
| `flags` | Conditional CLI entry points | `Run`, `RunE` |
| `flow` | Ternary, coalescing, error wrapping, fail-fast | `If`, `IfFn`, `Coalesce`, `Wrap`, `Must`, `MustMap` |
| `jsons` | JSON encoding and nested-map traversal | `Marshal`, `Unmarshal[T]`, `GetOK`, `Set` |
| `maths` | Integer math helpers | `DivCeil`, `Digits` |
| `narder` | Tiny leveled logger shared by the toolkit | `Info`, `Warn`, `Error`, `SetPrinter` |
| `orms` | GORM models, queries, pagination, DDL sync | `Query[T]`, `Paginate`, `SyncTablesSoft/Hard` |
| `pwd` | Argon2id password hashing | `Hash`, `MustHash`, `Verify`, `IsHashed` |
| `rands` | CSPRNG strings, picking, distribution, shuffle | `Crypto`, `Hex`, `Pick`, `Distribute` |
| `slice` | Generic slice utilities | `Map`, `Filter`, `ForEach`, `Defu` |
| `strs` | Character constants, wrapping, formatting/parsing | `Wrap`, `Trim*`, `FormatInt`, `ParseIntE` |
| `structs` | Map/struct conversion via `mapstructure` | `Map`, `To[T]`, `ToE[T]`, `Vo[T]` |
| `va` | Validator wrapper with redacted messages | `Struct`, `Errors`, `Var` |
| `vipers` | Typed Viper getters and hot reload | `Get[T]`, `Watch`, `RegisterUpdateHandler` |

---

## Quick Start

### HTTP service with Fiber + GORM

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
		body, err := fext.BodyVarser[CreateUser](c) // bind + validate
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

`fext.ErrorHandler` turns any returned `*fext.Fail`, `*fiber.Error`, or plain
error into a consistent JSON body. Internal error text is never echoed on 5xx
responses; it is logged instead.

### Typed, fluent queries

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

`Q[T]` creates a wrapper without a model, `QE[T]` uses `T` as the model,
`QM[T, M]` reads into `T` from model `M`, and `QT[T](db, table)` targets an
explicit table. Chainable methods mirror GORM; finishers return `(T, error)` or
`([]T, error)`. Every `I`-prefixed finisher (`IFirst`, `IFind`, `IPaginate`, …)
swallows the error and returns zero values.

### Pagination and sorting

```go
page, tx := orms.Paginate[User](
	orms.QE[User](db).Where("active = ?", true),
	orms.Pagination{Page: 2, Size: 20},
)
if tx.Error != nil {
	return tx.Error
}
// page.Total, page.Page, page.Content

// Safe, user-supplied sorting: invalid columns are rejected/skipped.
var sorters orms.Sorters
sorter := orms.Sorter{Column: "created_at", Desc: true}
if sorter.Valid() {
	db = db.Scopes(&sorter)
}
```

`Pagination.Scope` normalizes invalid page/size values on a copy, so it never
mutates your request struct. `Sorter.Valid` accepts bare identifiers only.

### JWT authentication

```go
app.Use(fext.JWTware("my-secret")) // protects every following route

token, err := fext.GenToken("user-42", "my-secret") // 30-day default
claims, err := fext.ParseToken(token, "my-secret")  // HS256/384/512 only
```

An empty secret panics at construction time. Parsing rejects non-HMAC
algorithms and requires an expiration claim.

For grouped configuration and access to the current user:

```go
auth := fext.NewJWT("my-secret")
app.Use(auth.Middleware)

app.Get("/me", func(c fiber.Ctx) error {
	claims := auth.Claims(c) // nil when unauthenticated
	if claims == nil {
		return fiber.ErrUnauthorized
	}
	return fext.JSON(c, fiber.StatusOK, claims)
})
```

### Config with hot reload

```go
if err := vipers.Config("config", "./config", "toml"); err != nil {
	panic(err)
}

vipers.Watch(func(e fsnotify.Event) {
	log.Println("config changed:", e.Name)
})

port := vipers.Int("server.port", 8080) // typed + default
debug := vipers.Bool("server.debug", false)
timeout := vipers.Duration("server.timeout", 30*time.Second)
```

`Watch` installs the watcher once; later handlers go through
`RegisterUpdateHandler` and run in registration order.

### Readable validation errors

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

Sensitive field names (`password`, `secret`, `token`, `apikey`, `salt`, `dsn`,
…) are always redacted as `***`. For a fully value-free, JSON-friendly result
use `va.Errors`, which returns `[]FieldError{{Field, Tag, Param}}`.

`Struct`, `Errors` and `MustStruct` take an optional struct tag name:
`va.Struct(config, "cfg")` reports that tag's value instead of the Go field
name, so configuration errors name the file key (`[smtp.tls:bogus]:[oneof-…]`).
Redaction follows the reported name; a missing tag keeps the Go field name.

Beyond the built-in tags, `required_unless_oneof=Field v1 v2` makes a field
required unless the referenced field holds one of the listed values; the
built-in `required_unless` only accepts field/value pairs.

---

## Package Guides

### `orms` — GORM wrapper

- **Connection.** `orms.DSN(driver, name, user, pass, host, port)` builds DSNs for
  MySQL/MariaDB, PostgreSQL, SQL Server, ClickHouse, and SQLite.
  `orms.Dialector(driver, dsn, name, query, prepare...)` returns the matching
  GORM dialector; `prepare=true` creates the server-side database first.
  `orms.New` / `orms.MustNew` open it with pool defaults
  (max idle 10, max open 100, lifetime 30m). SQLite is pinned to a single
  connection so concurrent writes cannot produce `SQLITE_BUSY`.
- **Migrations.** `orms.AutoMigrate(db, models...)` creates tables with
  MySQL/MariaDB `InnoDB` + `utf8mb4_bin` options.
- **Schema reconciliation.** `SyncTablesSoft` adds missing columns and keeps
  database-only columns (moved last and sorted). `SyncTablesHard` also drops
  columns that no longer exist in the struct. Columns keep the definitions the
  database created; only order, additions, and drops change. When the order
  already matches, no DDL runs. MySQL/MariaDB reorder in one `ALTER TABLE`;
  SQLite and ClickHouse rebuild from their own DDL; PostgreSQL and SQL Server
  rebuild in a transaction and restore indexes, constraints, foreign keys, and
  triggers.
- **Destructive helpers.** `Delete[T](tx, conds...)` rejects non-numeric string
  conditions because GORM treats a bare string as raw SQL (`"1 or 1=1"`).
  Use `DeleteByID[T](tx, id)` for primary keys or
  `DeleteWhere[T](tx, query, args...)` with developer-authored conditions.
  `ResetTables` drops and recreates tables in struct order; `Reset` drops and
  recreates the whole database (a no-op for SQLite).
- **JSON columns.** `orms.List[T]` and `orms.Dict[T]` implement `sql.Scanner`,
  `driver.Valuer`, and `GormDBDataType`, so they migrate and persist as JSON
  columns without a hand-written `type:` tag.
- **Logging.** `orms.LogPreset(writer, level)` returns a GORM logger.

### `fext` — Fiber v3 extensions

- **Binding.** `BodyParser/Varser`, `QueryParser/Varser`, `ParamsParser/Varser`,
  `RestParser/Varser`, `CookieParser/Varser`, `ReqHeaderParser/Varser`, and
  `FormData`. The `Varser` variants bind and then validate with `va.Struct`;
  bound structs may implement `Initializer` to run post-bind setup.
- **Errors.** `fext.Fail{Status, Code, Message, System}` is the portable error
  envelope. `ErrorHandler` resolves the status from `*Fail`, `*fiber.Error`, or
  a generic error, masks 5xx messages, and exposes `System` only when debug mode
  is enabled (`narder.SetDebugMode(true)`).
- **Responses.** `JSON`, `Status`, `SendString`, `Cache(seconds)`,
  `GetAuthorization(c, scheme...)`, `Listen`, and `MustListen`.
- **JWT.** `JWTware`, `GenToken`, `GenTokenWithID`, `ParseToken`, `JWTErrorHandler`,
  and the `JWT` manager (`NewJWT`, `Middleware`, `Claims`). Access tokens keep
  `ID == Subject`; refresh tokens use `GenTokenWithID` to separate `jti` from
  `sub`.

### `concur` — concurrency

```go
concur.Run(func() { taskA() }, func() { taskB() }) // fan out, join

pool := concur.NewPool(4) // 0 => runtime.NumCPU()
defer pool.Close()
pool.Submit(job)
pool.Wait()
```

Panics in tasks are recovered, logged at ERROR through `narder`, and swallowed so
a background task cannot crash the process. Call `SetPanicHandler` to re-panic
for fail-fast startup behavior. `Submit` after `Close` panics to catch misuse;
always call `Wait` before `Close` when you need completion.

### `vipers` — typed config

Every getter takes an optional default: `Get[T]`, `String`, `Bool`, `Int`,
`Int32`, `Int64`, `Uint*`, `Float64`, `Time`, `Duration`, `IntSlice`,
`StringSlice`, `StringMap*`, and `SizeInBytes`. `Config`/`MustConfig` load a
file; `Watch` installs the fsnotify watcher once; `RegisterUpdateHandler` adds
handlers for later; `Reload` dispatches to a snapshot of handlers under a lock.
`Validate`/`MustValidate` validate a config struct through `va`. An optional
name tag makes errors name the configuration key: `vipers.MustValidate(App,
"cfg")` panics with `invalid configuration:` followed by each failed
`[key]:[rule]`.

### `pwd` — password hashing

```go
hash, err := pwd.Hash("correct horse battery staple")
ok := pwd.Verify("correct horse battery staple", hash) // true
```

`Hash` returns an Argon2id PHC string; `IsHashed` recognizes one; `Verify`
compares in constant time. `MustHash` panics if the CSPRNG is unavailable
(never store an empty credential); `TryHash` returns `""` on failure instead.

### `va` — validation

- `Struct` returns a human-readable multi-line error with field, redacted value,
  and failed tag.
- `Errors` returns `[]FieldError` and never includes values, safe to serialize.
- `Var` validates a single value against a tag; `MustStruct` / `MustVar` panic.

### Utility packages

- **`slice`** — `Map`, `Filter` (always non-nil), `ForEach`, and `Defu` (the
  module-wide optional-argument helper: `Defu(default, args)`).
- **`strs`** — character constants (`Dot`, `Slash`, `Comma`, …), `Wrap`,
  `Unwrap`, `ToStart`, `ToEnd`, `TrimStart`, `TrimEnd`, `AnyPrefix`,
  `AnySuffix`, plus generic `Format*`/`Parse*` helpers that respect the target
  type's bit width.
- **`rands`** — `Crypto` and its alias `Char`, `Hex`, `CryptoDigits`,
  `CryptoPick`, `Pick`, `Distribute`, `DistributeStrict`, `BetweenTime`, and
  `FisherYatesShuffle`. `CharFast` uses `math/rand/v2` and must never be used
  for secrets.
- **`jsons`** — `Marshal`/`String` with an optional pretty mode, `Unmarshal[T]`,
  `I*` error-swallowing variants, `Map`, and panic-free nested traversal with
  `Get`, `GetOK`, and `Set`.
- **`maths`** — `DivCeil` (rounds toward positive infinity, zero divisor yields
  zero) and `Digits` (sign discarded).
- **`structs`** — `Map`, `To[T]` (silent), `ToE[T]`, and `Vo[T]` (decode then
  validate).
- **`dbg`** — `JSON`, `Struct`, `Err`, `Dump`, `File`; output goes through
  `narder` and reports the caller's file:line.
- **`narder`** — `Info`/`Warn`/`Error` and formatted variants. Configure with
  `SetOutput`, `SetFlags`, `SetLogger`, or `SetPrinter` (forward to `slog`,
  zap, zerolog, …). `SetDebugMode` controls diagnostic detail in `fext`.
- **`ask`** — `Read[T]`, `Line`, `ReadPassword` (no terminal echo, piped-input
  fallback), `Confirm`.
- **`flags`** — `Run(cond, fn)` and `RunE(cond, fn, continuer...)` for
  subcommand-style entry points. They exit the process by design; `RunE` exits
  1 on error, or returns the error when `continuer=true`.

---

## Design Notes

- **Generics over reflection.** Typed wrappers everywhere; reflection is only
  reached indirectly through `encoding/json`, `mapstructure`, validator, and
  Viper.
- **Errors are returned.** Libraries never call `log.Fatal` or `os.Exit`
  (the deliberate exception is `flags.Run`/`RunE`). `Must*` functions panic;
  `I*`/`Try*` functions return zero values.
- **Security invariants.** `orms.Delete` rejects injection-shaped conditions;
  `Sorter.Valid` allows bare identifiers; `va` redacts credentials; JWT parsing
  accepts HMAC only and requires expiry; 5xx responses never echo internal text.
- **Process-wide state is explicit and small.** `narder` (logger/debug flags),
  `va` (validator singleton), and `vipers` (global Viper instance) are the only
  shared mutable state. Configure them at startup.

---

## Testing

```bash
go build ./...
go vet ./...
go test ./...             # unit tests (in-memory SQLite)
go test -race -count=1 ./... # CI parity
```

Unit tests use the standard library `testing` package only and in-memory
SQLite. Integration tests for MySQL, PostgreSQL, SQL Server, and ClickHouse are
tag-gated and skipped unless the matching DSN environment variable is set:

```bash
docker compose -f orms/testdata/docker-compose.yml up -d
export ORMS_MYSQL_DSN=...
go test -tags integration ./orms/ -run 'TestSyncTablesEveryDriver|TestResetEveryDriver' -v
```

---

## Project Layout

```
natools4go/
├── ask/          # interactive CLI prompts
├── concur/       # goroutines, bounded pool, panic recovery
├── constraints/  # generic type constraints
├── dbg/          # debug printing through narder
├── fext/         # Fiber v3: binders, errors, JWT, cache
├── flags/        # conditional CLI entry points
├── flow/         # ternary, coalescing, wrapping, fail-fast
├── jsons/        # JSON encoding + nested map helpers
├── maths/        # integer math
├── narder/       # shared leveled logger
├── orms/         # GORM: models, query builder, pagination, DDL sync
├── pwd/          # Argon2id password hashing
├── rands/        # random strings, picking, distribution, shuffle
├── slice/        # generic slice utilities
├── strs/         # string helpers and character constants
├── structs/      # mapstructure conversion
├── va/           # validator wrapper
└── vipers/       # typed Viper config + hot reload
```

---

## License

[MIT](LICENSE) © natools4go contributors.

[简体中文](README-CN.md)
