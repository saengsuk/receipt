package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"receipt/templates"
)

func (h *Handler) LookupStudent(w http.ResponseWriter, r *http.Request) {
	sess := h.Sessions.GetOrCreate(w, r)
	studentID := r.FormValue("student_id")

	if studentID == "" {
		sess.ConfirmedStudent = nil
		renderHTML(w, http.StatusOK, templates.StudentFragment(nil, ""))
		return
	}

	student, err := h.Students.GetByStudentID(studentID)
	if err != nil {
		sess.ConfirmedStudent = nil
		errMsg := "Student ID not found"
		if !errors.Is(err, sql.ErrNoRows) {
			errMsg = "Lookup failed: " + err.Error()
		}
		renderHTML(w, http.StatusOK, templates.StudentFragment(nil, errMsg))
		return
	}

	sess.ConfirmedStudent = student
	renderHTML(w, http.StatusOK, templates.StudentFragment(student, ""))
}
