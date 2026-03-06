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

# Build binary
make build        # runs templ generate then go build -o receipt ./cmd/

# Run (after building)
./receipt -addr :8080 -db receipt.db

# Run with seeded sample items on first boot
./receipt -seed

# Dev shortcut (generate + run without building binary)
make dev
```

## Project Structure

```
cmd/main.go                  — entry point: wires DB, session store, handler, Chi router, static file serving
internal/db/
  db.go                      — Open(), migrate(), Seed()
  models.go                  — Item, Student, Receipt, ReceiptItem, ReceiptWithStudent structs
  items.go                   — ItemRepository interface + SQLite implementation
  students.go                — StudentRepository interface + SQLite implementation
  receipts.go                — ReceiptRepository interface + SQLite implementation
internal/session/session.go  — in-memory session store; CartItem type; session cart operations
internal/pdf/pdf.go          — PDF generation via chromedp (requires Chrome/Chromium installed)
internal/handler/
  handler.go                 — Handler struct; renderHTML/renderToString helpers; GET / index
  cart.go                    — POST /cart/add, POST /cart/update/{code}, DELETE /cart/remove/{code}
  student.go                 — POST /student/lookup
  receipt.go                 — POST /receipt (save + redirect), GET /receipt/{id}/pdf
  admin.go                   — all /admin/* routes
templates/
  layout.templ               — base HTML with Pico CSS CDN + HTMX script
  index.templ                — POS page (barcode input, cart section, student lookup, generate button)
  cart.templ                 — CartSection fragment (returned by all /cart/* HTMX endpoints)
  student.templ              — StudentFragment (returned by /student/lookup)
  receipt.templ              — ReceiptHTML for PDF (self-contained, logo as base64 data URI)
  admin_receipts.templ       — /admin/receipts page + AdminReceiptRows fragment for search
  admin_items.templ          — /admin/items page
  admin_students.templ       — /admin/students page
static/logo.png              — school logo (embedded into binary at build time via //go:embed static)
```

## Architecture

**Request flow (POS):**
1. Staff loads `GET /` → server reads session, renders `IndexPage` with current cart + student state
2. Barcode scan → `POST /cart/add` → handler looks up item, mutates in-memory session → returns `CartSection` HTML fragment swapped into `#cart-section`
3. Student lookup → `POST /student/lookup` → stores `*db.Student` on session → returns `StudentFragment` swapped into `#student-info`
4. Generate Receipt → `POST /receipt` → validates session (needs cart + student), saves to SQLite in a transaction, clears session, redirects to `GET /receipt/{id}/pdf`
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
- All HTMX responses are HTML fragments, never JSON

**Database:**
- SQLite via `modernc.org/sqlite` (pure Go, no CGO required)
- `MaxOpenConns(1)` to avoid SQLite concurrent-write issues
- Timestamps stored as INTEGER (Unix epoch via `unixepoch()`) and converted to `time.Time` on scan
- Item prices snapshotted into `receipt_items` at purchase time to preserve historical accuracy

**Logo in PDF:**
- `static/logo.png` is embedded into the binary via `//go:embed static` in `cmd/main.go`
- At startup the bytes are base64-encoded into a data URI string (`LogoDataURI`) and passed through `Handler` to `ReceiptHTML`
- This avoids chromedp failing to resolve relative file URLs during PDF rendering

**Admin auth:**
- `/admin/*` routes have no auth in Go. Authentication is handled externally by Nginx HTTP basic auth.

## Setup Notes

- Place the school logo at `static/logo.png` before building (the `logo.jpg` at the project root is the source; convert/copy to `static/logo.png`)
- Chrome or Chromium must be installed on the host for PDF generation
- Run with `-seed` once to populate sample uniform items
