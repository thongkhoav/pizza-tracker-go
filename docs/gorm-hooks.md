# GORM Hooks (Lifecycle Callbacks)

This document explains the **hooks** (lifecycle callbacks) used in `internal/models/orders.go` and when they run.

---

## What are hooks?

**Hooks** are methods you define on your model. GORM calls them automatically at specific points in a record’s lifecycle (e.g. before/after create, update, delete). You don’t call them yourself; GORM does when you use methods like `Create`, `Save`, or `Delete`.

---

## Hooks in this project

### 1. `Order.BeforeCreate`

```go
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = shortid.MustGenerate()
	}
	return nil
}
```

| Aspect | Description |
|--------|-------------|
| **When it runs** | Right **before** GORM inserts a new `Order` row (e.g. when you call `db.Create(&order)`). |
| **Purpose** | If the order has no `ID`, generate a short, URL-friendly ID so every order has a unique identifier. |
| **Signature** | `(o *Order)` is the record being created; `tx *gorm.DB` is the current transaction/session. Return `nil` on success, or an `error` to abort the create. |

---

### 2. `OrderItem.BeforeCreate`

```go
func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.ID == "" {
		oi.ID = shortid.MustGenerate()
	}
	return nil
}
```

| Aspect | Description |
|--------|-------------|
| **When it runs** | Right **before** GORM inserts a new `OrderItem` row (each line item when creating an order with items, or when creating items directly). |
| **Purpose** | Same as above: assign a short ID to the item if one wasn’t set. |
| **Signature** | Same pattern: receiver is the item being created, return `nil` or an `error`. |

---

## When do these hooks run?

They run only when GORM is **creating** rows:

- When you call `OrderModel.CreateOrder(order)` → that uses `db.Create(order)` → **Order.BeforeCreate** runs for the order, then **OrderItem.BeforeCreate** runs for each item in `order.Items`.
- They do **not** run on `Updates`, `Find`, or `Delete`.

So: **BeforeCreate** = “right before insert.”

---

## Flow example

```
Your code:  orderModel.CreateOrder(&order)
                │
                ▼
GORM:        Create(order)
                │
                ├─► Order.BeforeCreate(tx)   ← sets order.ID if empty
                │
                ├─► INSERT INTO orders ...
                │
                ├─► For each order.Items:
                │       OrderItem.BeforeCreate(tx)  ← sets item.ID if empty
                │       INSERT INTO order_items ...
                │
                ▼
            Returns to your code
```

---

## Other GORM lifecycle hooks (reference)

GORM supports more hooks; we only use **BeforeCreate** in this project.

| Hook | When it runs |
|------|-------------------------------|
| `BeforeCreate` | Before insert |
| `AfterCreate`  | After insert |
| `BeforeUpdate` | Before update |
| `AfterUpdate`  | After update |
| `BeforeSave`   | Before create or update |
| `AfterSave`    | After create or update |
| `BeforeDelete` | Before delete |
| `AfterDelete`  | After delete |

To use one, define a method on your model with the right name and signature, for example:

```go
func (m *MyModel) BeforeCreate(tx *gorm.DB) error {
	// ... use tx, modify m, return error to abort
	return nil
}
```

---

## Summary

- **Hooks** = methods GORM calls automatically at certain lifecycle points.
- In **orders.go**, **BeforeCreate** on `Order` and `OrderItem` ensures each new record gets a short ID when you don’t set one.
- They run only when GORM is creating rows (e.g. via `Create`), not on read or update.
