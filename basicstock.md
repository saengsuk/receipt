
---

Add basic stock management to this existing Go/Chi/Templ/SQLite receipt system.

**Schema changes** — add to `migrate()` in `internal/db/db.go`:
- Add `stock INTEGER NOT NULL DEFAULT 0` column to `items` table via idempotent `ALTER TABLE items ADD COLUMN stock INTEGER NOT NULL DEFAULT 0` (same pattern as existing `barcode` and `comment` column additions)
- Add new table `stock_movements`: `id, item_id (FK items), quantity_change INTEGER, reason TEXT (SALE/RESTOCK/SWAP_IN/SWAP_OUT), note TEXT nullable, receipt_id INTEGER nullable FK receipts, created_at INTEGER DEFAULT (unixepoch())`

**Model changes** — in `internal/db/models.go`:
- Add `Stock int` field to `Item` struct

**Repository changes** — in `internal/db/items.go`:
- Add `Stock` field scanning to all existing `scanItem` and `scanItemRow` functions

**Receipt transaction change** — in `internal/db/receipts.go` `Create()`:
- Inside the existing transaction, after inserting `receipt_items`, insert one `stock_movements` record per line item with `quantity_change = -quantity`, `reason = 'SALE'`, `receipt_id` linked

**New file** `internal/db/stock.go`:
- `StockRepository` interface and SQLite implementation with methods:
  - `CurrentStock(itemID int64) int` — `SELECT COALESCE(SUM(quantity_change),0) FROM stock_movements WHERE item_id = ?`
  - `AddMovement(itemID int64, change int, reason, note string, receiptID *int64) error`
  - `ListMovements(itemID int64) ([]StockMovement, error)`
  - `ListAllWithStock() ([]ItemWithStock, error)` — joins items with summed movements
- Add `StockMovement` and `ItemWithStock` structs to `models.go`

**Handler changes** — add `Stock db.StockRepository` to `Handler` struct in `internal/handler/handler.go`, wire it in `cmd/main.go`

**New file** `internal/handler/stock.go` with:
- `GET /admin/stock` → `AdminStock` — renders stock overview page
- `POST /admin/stock/restock` → `AdminRestock` — inserts RESTOCK movement, redirects back
- `POST /admin/stock/swap` → `AdminSwap` — looks up student by student_id for note reference, inserts SWAP_OUT + SWAP_IN in one transaction, redirects back
- `GET /admin/stock/{item_id}/movements` → `AdminStockMovements` — movement history page

**New templates** `templates/admin_stock.templ`:
- `AdminStockPage(items []db.ItemWithStock, allItems []db.Item)` — stock table with low stock warning badge (red) if stock <= 5, restock form, swap form
- `AdminStockMovementsPage(item db.Item, movements []db.StockMovement)` — movement history table

**Cart change** — in `templates/cart.templ` `CartSection`, add a small badge after each item's description showing current stock. Fetch stock per item using a passed-in `map[int64]int` stock map. Warn with red color if `stock - quantity <= 0`.
- Update `CartSection` signature to accept `stockMap map[int64]int`
- Update all three cart handlers in `internal/handler/cart.go` to fetch stock map and pass it
- Update `handler.Index` similarly

**New routes** — add to `r.Route("/admin", ...)` in `cmd/main.go`:
```
r.Get("/stock", h.AdminStock)
r.Post("/stock/restock", h.AdminRestock)
r.Post("/stock/swap", h.AdminSwap)
r.Get("/stock/{item_id}/movements", h.AdminStockMovements)
```
Add link to `/admin/stock` in `templates/layout.templ` nav.

**Do not modify** any existing receipt, student, or item management behaviour. Only add.

---
