package handler

import (
	"bytes"
	"context"
	"net/http"

	"receipt/internal/db"
	"receipt/internal/session"
	"receipt/templates"

	"github.com/a-h/templ"
)

// Handler holds all dependencies shared across HTTP handlers.
type Handler struct {
	Items       db.ItemRepository
	Students    db.StudentRepository
	Receipts    db.ReceiptRepository
	Stock       db.StockRepository
	Sessions    *session.Store
	LogoDataURI string
	PDF         func(html string) ([]byte, error)
}

// renderHTML renders a templ component to the response writer.
func renderHTML(w http.ResponseWriter, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	c.Render(context.Background(), w)
}

// renderToString renders a templ component to a string (for PDF generation).
func renderToString(c templ.Component) (string, error) {
	var buf bytes.Buffer
	err := c.Render(context.Background(), &buf)
	return buf.String(), err
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	sess := h.Sessions.GetOrCreate(w, r)
	cart, total := sess.Snapshot()
	errMsg := r.URL.Query().Get("error")
	stockMap := h.buildStockMap(cart)
	renderHTML(w, http.StatusOK, templates.IndexPage(cart, total, sess.ConfirmedStudent, errMsg, stockMap))
}

func (h *Handler) buildStockMap(cart []session.CartItem) map[int64]int {
	stockMap := make(map[int64]int)
	for _, ci := range cart {
		stockMap[ci.ItemID] = h.Stock.CurrentStock(ci.ItemID)
	}
	return stockMap
}
