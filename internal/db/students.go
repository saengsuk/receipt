package db

import (
	"database/sql"
	"fmt"
	"time"
)

type StudentRepository interface {
	GetByStudentID(studentID string) (*Student, error)
	GetByID(id int64) (*Student, error)
	List() ([]Student, error)
	Create(student Student) (*Student, error)
	Update(id int64, fullName, email string) error
	Delete(id int64) error
	BulkImport(students []Student) error
}

type studentRepo struct{ db *sql.DB }

func NewStudentRepository(db *sql.DB) StudentRepository { return &studentRepo{db: db} }

func (r *studentRepo) GetByStudentID(studentID string) (*Student, error) {
	row := r.db.QueryRow(
		`SELECT id, student_id, full_name, email, created_at FROM students WHERE student_id = ?`,
		studentID,
	)
	return scanStudent(row)
}

func (r *studentRepo) GetByID(id int64) (*Student, error) {
	row := r.db.QueryRow(
		`SELECT id, student_id, full_name, email, created_at FROM students WHERE id = ?`,
		id,
	)
	return scanStudent(row)
}

func (r *studentRepo) List() ([]Student, error) {
	rows, err := r.db.Query(
		`SELECT id, student_id, full_name, email, created_at FROM students ORDER BY full_name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		var createdAt int64
		if err := rows.Scan(&s.ID, &s.StudentID, &s.FullName, &s.Email, &createdAt); err != nil {
			return nil, err
		}
		s.CreatedAt = time.Unix(createdAt, 0)
		students = append(students, s)
	}
	return students, rows.Err()
}

func (r *studentRepo) Create(student Student) (*Student, error) {
	res, err := r.db.Exec(
		`INSERT INTO students (student_id, full_name, email) VALUES (?, ?, ?)`,
		student.StudentID, student.FullName, student.Email,
	)
	if err != nil {
		return nil, err
	}
	student.ID, _ = res.LastInsertId()
	student.CreatedAt = time.Now()
	return &student, nil
}

func (r *studentRepo) Update(id int64, fullName, email string) error {
	_, err := r.db.Exec(
		`UPDATE students SET full_name = ?, email = ? WHERE id = ?`,
		fullName, email, id,
	)
	return err
}

func (r *studentRepo) Delete(id int64) error {
	var count int
	r.db.QueryRow(`SELECT COUNT(*) FROM receipts WHERE student_id = ?`, id).Scan(&count)
	if count > 0 {
		return fmt.Errorf("cannot delete: student has %d receipt(s)", count)
	}
	_, err := r.db.Exec(`DELETE FROM students WHERE id = ?`, id)
	return err
}

func (r *studentRepo) BulkImport(students []Student) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, s := range students {
		_, err := tx.Exec(`
			INSERT INTO students (student_id, full_name, email)
			VALUES (?, ?, ?)
			ON CONFLICT(student_id) DO UPDATE SET
				full_name = excluded.full_name,
				email     = excluded.email
		`, s.StudentID, s.FullName, s.Email)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanStudent(row *sql.Row) (*Student, error) {
	var s Student
	var createdAt int64
	err := row.Scan(&s.ID, &s.StudentID, &s.FullName, &s.Email, &createdAt)
	if err != nil {
		return nil, err
	}
	s.CreatedAt = time.Unix(createdAt, 0)
	return &s, nil
}
