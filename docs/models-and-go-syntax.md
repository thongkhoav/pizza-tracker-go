# Models and Go Syntax

This document explains the Go syntax used in `internal/models/orders.go`, including structs, slice literals, and pointers.

---

## Slice literals

```go
var (
	OrderStatuses = []string{"Order placed", "Order confirmed", "Order shipped", "Order delivered", "Order cancelled"}
	PizzaTypes    = []string{"Margherita", "Pepperoni", "Cheese", "Veggie", "Hawaiian"}
	PizzaSizes    = []string{"Small", "Medium", "Large", "X-Large"}
)
```

- **`var Name =`** — Declares a package-level variable and assigns a value.
- **`[]string`** — Type: a **slice** of strings (Go’s dynamic list of strings).
- **`{ "a", "b", ... }`** — **Composite literal**: initializes the slice with the listed values.

So each of these variables is a slice of strings holding the allowed values for status, pizza type, and size.

---

## Struct and pointer: `OrderModel`

```go
type OrderModel struct {
	DB *gorm.DB
}
```

### What this means

- **`type OrderModel struct { ... }`** — Defines a new type named `OrderModel` whose underlying type is a **struct** (a group of fields).
- **`DB *gorm.DB`** — A field named `DB` with type **pointer to `gorm.DB`** (written `*gorm.DB`). In Go, **`*` in a type** means “pointer to that type”.

### Why use `*` (pointer)?

1. **Share one DB connection** — The database connection is usually created once at startup. Using `*gorm.DB` lets many `OrderModel` instances (and other code) share the **same** connection by passing that pointer. If the field were `gorm.DB` (no `*`), each struct would get its **own copy**, which is not what you want for a shared DB handle.

2. **Optional / nil** — A pointer can be `nil` (no DB yet). That’s useful when a DB might not be set or when testing with a nil receiver.

3. **Avoid copying** — Copying a pointer is just copying an address. Copying a full `gorm.DB` would be heavier and could lead to incorrect behavior (e.g. connection state).

So **`*gorm.DB`** means “reference to a single, shared GORM DB connection,” which is the usual pattern in Go for database handles.

---

## Struct field as pointer: `Handler.orders`

In `cmd/handlers.go`:

```go
type Handler struct {
	orders *models.OrderModel
}
```

Here **`orders`** is a **pointer to** `OrderModel`, not a copy. Why?

1. **You pass in a pointer when wiring** — At startup you create one `OrderModel` (e.g. from `InitDB`) and pass it into the handler. That value is a pointer (`*models.OrderModel`). The field type matches what you pass so the handler holds the **same** instance.

2. **One shared OrderModel** — The app should use a single orders layer (one DB, one `OrderModel`). Storing `*models.OrderModel` means “this handler uses that shared OrderModel.” If the field were `models.OrderModel` (value), the handler would get a **copy**; you’d have two OrderModels and no need to copy.

3. **Optional / nil** — A pointer can be `nil` (e.g. in tests or before dependency injection). A value type is always a non-nil struct.

4. **Idiomatic Go** — Dependencies (services, models) are usually passed and stored as pointers so everyone shares the same instance.

So **`orders *models.OrderModel`** means “Handler uses the shared OrderModel,” not “Handler owns a copy of OrderModel.”

---

## `*` vs `&`: when to use which

In types and in expressions, **`*`** and **`&`** mean different things.

### `*` (asterisk) — “pointer to” or “dereference”

**In a type** (e.g. return type, parameter, field): means “pointer to that type.”

```go
func InitDB(dataSourceName string) (*DBModel, error)
//              ^^^^^^^^
//              “pointer to DBModel” — the function returns a pointer, not a copy
```

So the function returns a **pointer** to a `DBModel`. Callers get one shared value; no big struct copy.

**In an expression** (not in a type): “dereference” — follow the pointer to get the value it points to. (Not used in the examples above.)

### `&` (ampersand) — “address of”

**In an expression**: “take the address of this value” — you get a **pointer** to it.

Example from `internal/models/models.go`:

| Code | Meaning |
|------|--------|
| `&gorm.Config{}` | Create a new `gorm.Config{}`, then take its address. `gorm.Open` expects a `*gorm.Config`, so we pass a pointer. |
| `&Order{}`, `&OrderItem{}` | Create new empty structs and take their addresses. `AutoMigrate` expects pointers to the model types. |
| `return &DBModel{ ... }` | Create a new `DBModel` value, then take its address. The return type is `*DBModel`, so we return a pointer to that value. |

### Rule of thumb

- **`*` in a type** → “pointer to” (e.g. `*DBModel` = pointer to DBModel).
- **`&` in an expression** → “address of this value” (e.g. `&DBModel{}` = pointer to a new DBModel).

So: “This function returns a **pointer**” → return type uses `*` (`*DBModel`). “This function needs to **return** a pointer” → you build a value and take its address with `&` (`return &DBModel{ ... }`). “This API wants a **pointer**” → you pass the address of a value (`&Order{}`, `&gorm.Config{}`).

### Why use pointers here?

1. **Return `*DBModel`** — One shared DB connection; everyone uses the same pointer. No copying the struct (and its `*gorm.DB`).
2. **`&Order{}`, `&OrderItem{}`** — GORM’s `AutoMigrate` is defined to take pointers so it can work with the same struct in memory.
3. **`&gorm.Config{}`** — `gorm.Open` is defined to take `*gorm.Config`; we create a config and pass its address.

---

## Summary

| Syntax        | Meaning                                      |
|---------------|----------------------------------------------|
| `[]string{...}` | Slice of strings, initialized with values   |
| `type X struct { ... }` | New type `X` as a struct with fields     |
| `*gorm.DB`    | Pointer to `gorm.DB` (shared DB connection)  |
| `orders *models.OrderModel` | Struct field as pointer = shared dependency (see Handler) |
| `*` in a type | “Pointer to” that type (e.g. `*DBModel`)    |
| `&` in an expression | “Address of” a value (e.g. `&DBModel{}`) |
