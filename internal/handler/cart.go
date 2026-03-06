package handler

import (
	"net/http"
	"strconv"

	"receipt/internal/session"
	"receipt/templates"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) AddToCart(w http.ResponseWriter, r *http.Request) {
	sess := h.Sessions.GetOrCreate(w, r)
	code := r.FormValue("code")

	var errMsg string
	if code == "" {
		errMsg = "Please enter an item code."
	} else {
		item, err := h.Items.GetByInput(code)
		if err != nil {
			errMsg = "Item not found: " + code
		} else {
			stock := h.Stock.CurrentStock(item.ID)
			inCart := sess.CartQuantity(item.ID)
			if stock <= inCart {
				errMsg = item.Description + " is out of stock."
			} else {
				sess.AddOrIncrement(session.CartItem{
					ItemID:      item.ID,
					Code:        item.Code,
					Description: item.Description,
					Price:       item.Price,
					Quantity:    1,
				})
			}
		}
	}

	cart, total := sess.Snapshot()
	renderHTML(w, http.StatusOK, templates.CartSection(cart, total, errMsg, h.buildStockMap(cart)))
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	sess := h.Sessions.GetOrCreate(w, r)
	code := chi.URLParam(r, "code")
	qty, _ := strconv.Atoi(r.FormValue("quantity"))
	sess.UpdateQuantity(code, qty)

	cart, total := sess.Snapshot()
	renderHTML(w, http.StatusOK, templates.CartSection(cart, total, "", h.buildStockMap(cart)))
}

func (h *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	sess := h.Sessions.GetOrCreate(w, r)
	code := chi.URLParam(r, "code")
	sess.Remove(code)

	cart, total := sess.Snapshot()
	renderHTML(w, http.StatusOK, templates.CartSection(cart, total, "", h.buildStockMap(cart)))
}
