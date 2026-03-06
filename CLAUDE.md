# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Install templ CLI (once)
go install github.com/a-h/templ/cmd/templ@latest

# Fetch / tidy Go dependencies
go mod tidy

# Compile .templ files → *_templ.go (must run after any template change)
templ generate

# Build binary (local)
task build        # runs templ generate then go build -o receipt ./cmd/

# Build for Linux amd64 (server deployment)
task build-linux  # produces receipt-linux-amd64

# Run (after building)
./receipt -addr :8080 -db receipt.db

# Run with seeded sample data (10 items + 10 students) on first boot
./receipt -seed

# Dev shortcut (generate + run without producing a binary)
task dev

# Clean build artifacts, generated templates, and database
task clean
```

## Project Structure

```
cmd/main.go                  — entry point: wires DB, session store, handler, Chi router, static file serving
internal/db/
  db.go                      — Open(), migrate(), Seed()
  models.go                  — Item, Student, Receipt, ReceiptItem, ReceiptWithStudent, StockMovement, ItemWithStock structs
  items.go                   — ItemRepository interface + SQLite implementation (no category field)
  students.go                — StudentRepository interface + SQLite implementation
  receipts.go                — ReceiptRepository interface + SQLite implementation
  stock.go                   — StockRepository interface + SQLite implementation
internal/session/session.go  — in-memory session store; CartItem type; session cart operations
internal/pdf/pdf.go          — PDF generation via chromedp (requires Chrome/Chromium installed)
internal/handler/
  handler.go                 — Handler struct; renderHTML/renderToString helpers; GET / index; buildStockMap helper
  cart.go                    — POST /cart/add, POST /cart/update/{code}, DELETE /cart/remove/{code}
  student.go                 — POST /student/lookup
  receipt.go                 — POST /receipt (save + redirect), GET /receipt/{id}/pdf
  admin.go                   — /admin/items, /admin/students, /admin/receipts routes (CRUD + CSV import + sort)
  stock.go                   — /admin/stock routes (overview, restock, swap, movement history)
templates/
  layout.templ               — base HTML with Pico CSS CDN + HTMX script; nav: POS / Receipts / Items / Students / Stock
  index.templ                — POS page (barcode input, cart section, student lookup, memo field, generate button)
  cart.templ                 — CartSection fragment; accepts stockMap map[int64]int to show live stock badges
  student.templ              — StudentFragment (returned by /student/lookup)
  receipt.templ              — ReceiptHTML for PDF (logo, student info, items table, optional memo, exchange policy footer)
  admin_receipts.templ       — /admin/receipts page + AdminReceiptRows fragment for search
  admin_items.templ          — /admin/items page; AdminItemRow + AdminItemEditRow for inline editing
  admin_students.templ       — /admin/students page; AdminStudentRow + AdminStudentEditRow for inline editing
  admin_stock.templ          — /admin/stock overview + AdminStockMovementsPage for per-item history
static/logo.png              — school logo (embedded into binary at build time via //go:embed static)
```

## Architecture

**Request flow (POS):**
1. Staff loads `GET /` → server reads session, renders `IndexPage` with current cart + student state + stock map
2. Barcode scan → `POST /cart/add` → handler looks up item, mutates in-memory session → returns `CartSection` HTML fragment swapped into `#cart-section`; stock badge shown per item
3. Student lookup → `POST /student/lookup` → stores `*db.Student` on session → returns `StudentFragment` swapped into `#student-info`
4. Generate Receipt → `POST /receipt` → validates session (needs cart + student), saves to SQLite in a transaction (receipt → receipt_items → stock_movements SALE records), clears session, redirects to `GET /receipt/{id}/pdf`
5. PDF download → fetches full receipt from DB, renders `ReceiptHTML` to string, passes to `pdf.Generate()` (chromedp), serves with `Content-Disposition: attachment`

**Session management:**
- In-memory `map[string]*Session` in `internal/session`. Session ID stored in a browser cookie (`sid`). Each `Session` holds a `[]CartItem` and a `*db.Student` for the confirmed student.
- No persistence — server restart clears all carts. This is intentional for a single-machine shop deployment.

**Templ compilation:**
- `.templ` files are the source of truth. `templ generate` compiles them to `*_templ.go` files. The generated files are what Go compiles. Never edit `*_templ.go` directly.
- After any `.templ` change, run `templ generate` before building.

**HTMX pattern:**
- All `/cart/*` endpoints return `CartSection` (inner HTML for `#cart-section`)
- `/student/lookup` returns `StudentFragment` (inner HTML for `#student-info`)
- Admin search (`GET /admin/receipts` with `HX-Request` header) returns `AdminReceiptRows` (inner HTML for `#receipt-rows`)
- Admin edit rows (`GET /admin/items/{id}/edit`, `GET /admin/students/{id}/edit`) return a single `<tr>` swapped inline
- All HTMX responses are HTML fragments, never JSON

**Database:**
- SQLite via `modernc.org/sqlite` (pure Go, no CGO required)
- `MaxOpenConns(1)` to avoid SQLite concurrent-write issues
- Timestamps stored as INTEGER (Unix epoch via `unixepoch()`) and converted to `time.Time` on scan
- Item prices snapshotted into `receipt_items` at purchase time to preserve historical accuracy
- Idempotent `ALTER TABLE` statements in `migrate()` handle column additions on existing databases
- `items` table has no `category` column (removed); `email` on students defaults to `''` (optional)
- `receipts` table has a `comment TEXT NOT NULL DEFAULT ''` column for staff memos

**Stock management:**
- Stock is never stored directly on items — it is always derived from `SUM(stock_movements.quantity_change)` for a given item
- `stock_movements` reasons: `SALE` (auto on receipt), `RESTOCK` (manual), `SWAP_IN` (item returned), `SWAP_OUT` (replacement given out)
- SALE movements are inserted inside the receipt transaction — stock and receipt are always consistent
- The POS cart shows a live stock badge per item; badge turns red when cart quantity would exceed available stock
- Items with stock ≤ 5 are highlighted red on the `/admin/stock` page

**Admin inline editing:**
- Items and students support inline row editing via HTMX: Edit button swaps the `<tr>` with an edit form; Save refreshes the full page; Cancel restores the original row
- Deleting a student is blocked if they have any receipts; item deletion is always allowed

**Admin sorting:**
- `/admin/items` and `/admin/students` support `?sort=<column>&dir=asc|desc` query params
- Sorting is done in Go (not SQL); clickable column headers toggle asc/desc with ▲/▼ indicators

**Logo in PDF:**
- `static/logo.png` is embedded into the binary via `//go:embed static` in `cmd/main.go`
- At startup the bytes are base64-encoded into a data URI string (`LogoDataURI`) and passed through `Handler` to `ReceiptHTML`
- This avoids chromedp failing to resolve relative file URLs during PDF rendering

**Admin auth:**
- `/admin/*` routes have no auth in Go. Authentication is handled externally by Nginx HTTP basic auth.

## Setup Notes

- Place the school logo at `static/logo.png` before building (the `logo.jpg` at the project root is the source; convert/copy to `static/logo.png`)
- Chrome or Chromium must be installed on the host for PDF generation
- Run with `-seed` once to populate sample data (10 uniform items + 10 students)
- Existing databases upgrade automatically on restart via idempotent `ALTER TABLE` migrations — no need to delete the DB file
