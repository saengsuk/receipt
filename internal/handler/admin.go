package handler

import (
	"encoding/csv"
	"net/http"
	"sort"
	"strconv"

	"receipt/internal/db"
	"receipt/templates"

	"github.com/go-chi/chi/v5"
)

func itemSortKey(r *http.Request) (by, dir string) {
	by = r.URL.Query().Get("sort")
	dir = r.URL.Query().Get("dir")
	if by == "" {
		by = "description"
	}
	if dir != "desc" {
		dir = "asc"
	}
	return
}

func studentSortKey(r *http.Request) (by, dir string) {
	by = r.URL.Query().Get("sort")
	dir = r.URL.Query().Get("dir")
	if by == "" {
		by = "full_name"
	}
	if dir != "desc" {
		dir = "asc"
	}
	return
}

func sortItems(items []db.Item, by, dir string) {
	sort.SliceStable(items, func(i, j int) bool {
		var less bool
		switch by {
		case "code":
			less = items[i].Code < items[j].Code
		case "price":
			less = items[i].Price < items[j].Price
		case "active":
			less = items[i].Active && !items[j].Active
		default:
			less = items[i].Description < items[j].Description
		}
		if dir == "desc" {
			return !less
		}
		return less
	})
}

func sortStudents(students []db.Student, by, dir string) {
	sort.SliceStable(students, func(i, j int) bool {
		var less bool
		switch by {
		case "student_id":
			less = students[i].StudentID < students[j].StudentID
		case "email":
			less = students[i].Email < students[j].Email
		default:
			less = students[i].FullName < students[j].FullName
		}
		if dir == "desc" {
			return !less
		}
		return less
	})
}

// ── Receipts ────────────────────────────────────────────────────────────────

func (h *Handler) AdminReceipts(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")

	receipts, err := h.Receipts.List(studentID, dateFrom, dateTo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		renderHTML(w, http.StatusOK, templates.AdminReceiptRows(receipts))
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminReceiptsPage(receipts))
}

// ── Items ────────────────────────────────────────────────────────────────────

func (h *Handler) AdminItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.Items.List(true)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	by, dir := itemSortKey(r)
	sortItems(items, by, dir)
	renderHTML(w, http.StatusOK, templates.AdminItemsPage(items, by, dir))
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	price, _ := strconv.ParseFloat(r.FormValue("price"), 64)
	item := db.Item{
		Code:        r.FormValue("code"),
		Barcode:     r.FormValue("barcode"),
		Description: r.FormValue("description"),
		Price:       price,
	}
	if _, err := h.Items.Create(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminItems(w, r)
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	price, _ := strconv.ParseFloat(r.FormValue("price"), 64)
	if err := h.Items.Update(id, r.FormValue("barcode"), r.FormValue("description"), price); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminItems(w, r)
}

func (h *Handler) ToggleItem(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Items.ToggleActive(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminItems(w, r)
}

func (h *Handler) GetItemEditRow(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	item, err := h.Items.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminItemEditRow(*item))
}

func (h *Handler) GetItemRow(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	item, err := h.Items.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminItemRow(*item))
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Items.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminItems(w, r)
}

func (h *Handler) ImportItems(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("csv")
	if err != nil {
		http.Error(w, "missing csv file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		http.Error(w, "invalid csv: "+err.Error(), http.StatusBadRequest)
		return
	}

	var items []db.Item
	for _, row := range records {
		if len(row) < 3 {
			continue
		}
		price, _ := strconv.ParseFloat(row[2], 64)
		item := db.Item{Code: row[0], Description: row[1], Price: price}
		if len(row) >= 4 {
			item.Barcode = row[3]
		}
		items = append(items, item)
	}
	if err := h.Items.BulkImport(items); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminItems(w, r)
}

func (h *Handler) refreshAdminItems(w http.ResponseWriter, r *http.Request) {
	items, _ := h.Items.List(true)
	renderHTML(w, http.StatusOK, templates.AdminItemsPage(items, "description", "asc"))
}

// ── Students ─────────────────────────────────────────────────────────────────

func (h *Handler) AdminStudents(w http.ResponseWriter, r *http.Request) {
	students, err := h.Students.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	by, dir := studentSortKey(r)
	sortStudents(students, by, dir)
	renderHTML(w, http.StatusOK, templates.AdminStudentsPage(students, by, dir))
}

func (h *Handler) CreateStudent(w http.ResponseWriter, r *http.Request) {
	student := db.Student{
		StudentID: r.FormValue("student_id"),
		FullName:  r.FormValue("full_name"),
		Email:     r.FormValue("email"),
	}
	if _, err := h.Students.Create(student); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminStudents(w, r)
}

func (h *Handler) UpdateStudent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Students.Update(id, r.FormValue("full_name"), r.FormValue("email")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminStudents(w, r)
}

func (h *Handler) ImportStudents(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("csv")
	if err != nil {
		http.Error(w, "missing csv file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		http.Error(w, "invalid csv: "+err.Error(), http.StatusBadRequest)
		return
	}

	var students []db.Student
	for _, row := range records {
		if len(row) < 2 {
			continue
		}
		s := db.Student{StudentID: row[0], FullName: row[1]}
		if len(row) >= 3 {
			s.Email = row[2]
		}
		students = append(students, s)
	}
	if err := h.Students.BulkImport(students); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminStudents(w, r)
}

func (h *Handler) GetStudentEditRow(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	student, err := h.Students.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminStudentEditRow(*student))
}

func (h *Handler) GetStudentRow(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	student, err := h.Students.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderHTML(w, http.StatusOK, templates.AdminStudentRow(*student))
}

func (h *Handler) DeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := h.Students.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.refreshAdminStudents(w, r)
}

func (h *Handler) refreshAdminStudents(w http.ResponseWriter, r *http.Request) {
	students, _ := h.Students.List()
	renderHTML(w, http.StatusOK, templates.AdminStudentsPage(students, "full_name", "asc"))
}
