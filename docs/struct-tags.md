# Struct Tags (Backtick String Metadata)

This document explains the **struct tags** in Go: the backtick strings behind field types that provide metadata to libraries like GORM and `encoding/json`.

---

## What is the backtick string?

```go
ID string `gorm:"primaryKey;size:14" json:"id"`
//         ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
//         struct tag — one string in backticks
```

- **Syntax:** A single string in **backticks** (`` ` ``) after the field type.
- **Format:** `key:"value"` pairs, separated by spaces: `` `key1:"value1" key2:"value2"` ``.
- **Purpose:** Metadata for libraries that use **reflection** to inspect the struct. They don’t change the field’s type; they describe how to use it (e.g. DB column, JSON key).

---

## Tags used in this project

### 1. `gorm:"..."` — GORM (database)

Tells GORM how to map the field to the database and what constraints to use.

| Tag value | Meaning | Example |
|-----------|---------|--------|
| `primaryKey` | This field is the primary key | `ID`, `OrderItem.ID` |
| `size:14` | Column max length (e.g. for short IDs) | `ID`, `OrderID` |
| `not null` | Column is NOT NULL | Most string/time fields |
| `foreignKey:OrderID;references:ID` | `OrderItem.OrderID` references `Order.ID` (one-to-many) | `Order.Items` |
| `type:text` | Use a TEXT column | `Instructions` |
| `index` | Create an index on this column | `OrderID` |

**From `internal/models/orders.go`:**

```go
type Order struct {
	ID           string      `gorm:"primaryKey;size:14" json:"id"`
	Status       string      `gorm:"not null" json:"status"`
	CustomerName string      `gorm:"not null" json:"customerName"`
	// ...
	Items        []OrderItem `gorm:"foreignKey:OrderID;references:ID" json:"pizzas"`
}

type OrderItem struct {
	ID           string `gorm:"primaryKey;size:14" json:"id"`
	OrderID      string `gorm:"index;size:14;not null" json:"orderId"`
	Instructions string `gorm:"type:text" json:"instructions"`
}
```

Multiple GORM options are separated by `;` (e.g. `primaryKey;size:14`).

---

### 2. `json:"..."` — encoding/json (API)

Tells the `encoding/json` package the JSON key name when marshaling/unmarshaling (HTTP request/response bodies).

| Tag value | Meaning |
|-----------|--------|
| `json:"id"` | In JSON this field appears as `"id"` |
| `json:"customerName"` | In JSON this field appears as `"customerName"` |
| `json:"pizzas"` | The slice is serialized under the key `"pizzas"` |
| `json:"-"` | This field is omitted from JSON (optional; not used here) |

So the **Go** field name can differ from the **JSON** key (e.g. `CustomerName` in Go ↔ `"customerName"` in JSON).

---

## One field, two tags

```go
CustomerName string `gorm:"not null" json:"customerName"`
//            ^^^^^^   ^^^^^^^^^^^^^  ^^^^^^^^^^^^^^^^^
//            type     GORM options   JSON key name
```

- **In Go:** The field is `CustomerName`.
- **In the database (GORM):** Column is NOT NULL; name follows GORM’s default (often snake_case like `customer_name`).
- **In JSON:** The key is `"customerName"` in request/response bodies.

---

## Summary

| Concept | Description |
|---------|-------------|
| **Struct tag** | Backtick string `` `key:"value" ...` `` after a field type |
| **`gorm:"..."`** | Tells GORM: primary key, size, not null, foreign key, index, column type |
| **`json:"..."`** | Tells `encoding/json` the key name for this field in JSON |
| **Reflection** | Libraries read tags at runtime to know how to map struct ↔ DB/JSON |

Tags are only metadata; the compiler ignores them. Libraries that use the struct (GORM, `json`, etc.) read the tags via reflection and use them for mapping and validation.
