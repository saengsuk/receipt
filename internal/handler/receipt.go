package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"receipt/internal/db"
	"receipt/templates"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) CreateReceipt(w http.ResponseWriter, r *http.Request) {
	sess := h.Sessions.GetOrCreate(w, r)
	cart, total := sess.Snapshot()

	if len(cart) == 0 {
		http.Redirect(w, r, "/?error=Cart+is+empty", http.StatusSeeOther)
		return
	}
	if sess.ConfirmedStudent == nil {
		http.Redirect(w, r, "/?error=No+student+confirmed", http.StatusSeeOther)
		return
	}

	// Stock check — re-validate at checkout in case stock changed since items were added to cart
	for _, ci := range cart {
		if stock := h.Stock.CurrentStock(ci.ItemID); stock < ci.Quantity {
			http.Redirect(w, r, "/?error="+ci.Description+" is out of stock.", http.StatusSeeOther)
			return
		}
	}

	var items []db.ReceiptItem
	for _, ci := range cart {
		items = append(items, db.ReceiptItem{
			ItemID:          ci.ItemID,
			ItemCode:        ci.Code,
			ItemDescription: ci.Description,
			ItemPrice:       ci.Price,
			Quantity:        ci.Quantity,
			Subtotal:        ci.Subtotal(),
		})
	}

	receipt, err := h.Receipts.Create(sess.ConfirmedStudent.ID, items, total, r.FormValue("comment"))
	if err != nil {
		http.Error(w, "Failed to save receipt: "+err.Error(), http.StatusInternalServerError)
		return
	}

	sess.Clear()
	http.Redirect(w, r, fmt.Sprintf("/receipt/%d/pdf", receipt.ID), http.StatusSeeOther)
}

func (h *Handler) DownloadReceiptPDF(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid receipt ID", http.StatusBadRequest)
		return
	}

	rws, err := h.Receipts.GetWithDetails(id)
	if err != nil {
		http.Error(w, "Receipt not found", http.StatusNotFound)
		return
	}

	htmlStr, err := renderToString(templates.ReceiptHTML(rws.Receipt, rws.Student, rws.Items, h.LogoDataURI))
	if err != nil {
		http.Error(w, "Failed to render receipt: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := h.PDF(htmlStr)
	if err != nil {
		http.Error(w, "Failed to generate PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="receipt-%d.pdf"`, id))
	w.Write(pdfBytes)
}
