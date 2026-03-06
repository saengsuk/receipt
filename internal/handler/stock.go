package handler

import (
	"net/http"
	"strconv"

	"receipt/templates"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) AdminStock(w http.ResponseWriter, r *http.Request) {
	items, err := h.Stock.ListAllWithStock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	allItems, err := h.Items.List(true)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminStockPage(items, allItems))
}

func (h *Handler) AdminRestock(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.ParseInt(r.FormValue("item_id"), 10, 64)
	if err != nil || itemID == 0 {
		http.Error(w, "invalid item", http.StatusBadRequest)
		return
	}
	qty, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil || qty <= 0 {
		http.Error(w, "quantity must be a positive number", http.StatusBadRequest)
		return
	}
	note := r.FormValue("note")
	if err := h.Stock.AddMovement(itemID, qty, "RESTOCK", note, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/stock", http.StatusSeeOther)
}

func (h *Handler) AdminSwap(w http.ResponseWriter, r *http.Request) {
	outItemID, err := strconv.ParseInt(r.FormValue("out_item_id"), 10, 64)
	if err != nil || outItemID == 0 {
		http.Error(w, "invalid item given out", http.StatusBadRequest)
		return
	}
	inItemID, err := strconv.ParseInt(r.FormValue("in_item_id"), 10, 64)
	if err != nil || inItemID == 0 {
		http.Error(w, "invalid item returned", http.StatusBadRequest)
		return
	}
	qty, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil || qty <= 0 {
		http.Error(w, "quantity must be a positive number", http.StatusBadRequest)
		return
	}

	// Build a note from student ID if provided
	note := r.FormValue("student_id")
	if student, err := h.Students.GetByStudentID(note); err == nil {
		note = student.StudentID + " — " + student.FullName
	}

	// SWAP_IN: returned item goes back to stock (+qty)
	if err := h.Stock.AddMovement(inItemID, qty, "SWAP_IN", note, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// SWAP_OUT: replacement item leaves stock (-qty)
	if err := h.Stock.AddMovement(outItemID, -qty, "SWAP_OUT", note, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/stock", http.StatusSeeOther)
}

func (h *Handler) AdminStockMovements(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.ParseInt(chi.URLParam(r, "item_id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}
	item, err := h.Items.GetByID(itemID)
	if err != nil {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}
	movements, err := h.Stock.ListMovements(itemID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminStockMovementsPage(*item, movements))
}
