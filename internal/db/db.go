package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", path+"?_journal=WAL&_timeout=5000")
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)
	if err := migrate(database); err != nil {
		return nil, err
	}
	return database, nil
}

func migrate(database *sql.DB) error {
	_, err := database.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			code        TEXT    NOT NULL UNIQUE,
			barcode     TEXT    UNIQUE,
			description TEXT    NOT NULL,
			price       REAL    NOT NULL,
			active      INTEGER NOT NULL DEFAULT 1,
			created_at  INTEGER NOT NULL DEFAULT (unixepoch())
		);

		CREATE TABLE IF NOT EXISTS students (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id  TEXT    NOT NULL UNIQUE,
			full_name   TEXT    NOT NULL,
			email       TEXT    NOT NULL DEFAULT '',
			created_at  INTEGER NOT NULL DEFAULT (unixepoch())
		);

		CREATE TABLE IF NOT EXISTS receipts (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id  INTEGER NOT NULL REFERENCES students(id),
			total       REAL    NOT NULL,
			comment     TEXT    NOT NULL DEFAULT '',
			created_at  INTEGER NOT NULL DEFAULT (unixepoch())
		);

		CREATE TABLE IF NOT EXISTS receipt_items (
			id               INTEGER PRIMARY KEY AUTOINCREMENT,
			receipt_id       INTEGER NOT NULL REFERENCES receipts(id),
			item_id          INTEGER NOT NULL,
			item_code        TEXT    NOT NULL,
			item_description TEXT    NOT NULL,
			item_price       REAL    NOT NULL,
			quantity         INTEGER NOT NULL,
			subtotal         REAL    NOT NULL
		);

		CREATE TABLE IF NOT EXISTS stock_movements (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id         INTEGER NOT NULL REFERENCES items(id),
			quantity_change INTEGER NOT NULL,
			reason          TEXT    NOT NULL,
			note            TEXT,
			receipt_id      INTEGER REFERENCES receipts(id),
			created_at      INTEGER NOT NULL DEFAULT (unixepoch())
		);
	`)
	if err != nil {
		return err
	}
	// Idempotent column additions for existing databases.
	database.Exec(`ALTER TABLE items ADD COLUMN barcode TEXT UNIQUE`)
	database.Exec(`ALTER TABLE receipts ADD COLUMN comment TEXT NOT NULL DEFAULT ''`)
	return nil
}

func Seed(database *sql.DB) error {
	items := []struct {
		code, barcode, desc string
		price               float64
	}{
		{"UNF-001", "8850001000011", "White Shirt (Size S)", 250.00},
		{"UNF-002", "8850001000028", "White Shirt (Size M)", 250.00},
		{"UNF-003", "8850001000035", "White Shirt (Size L)", 250.00},
		{"UNF-004", "8850001000042", "Navy Trousers (Size 28)", 350.00},
		{"UNF-005", "8850001000059", "Navy Trousers (Size 30)", 350.00},
		{"UNF-006", "8850001000066", "Navy Trousers (Size 32)", 350.00},
		{"UNF-007", "8850001000073", "School Tie", 150.00},
		{"UNF-008", "8850001000080", "School Belt", 120.00},
		{"UNF-009", "8850001000097", "School Bag", 450.00},
		{"UNF-010", "8850001000103", "PE Shorts (Size M)", 200.00},
	}
	for _, item := range items {
		_, err := database.Exec(
			`INSERT OR IGNORE INTO items (code, barcode, description, price) VALUES (?, ?, ?, ?)`,
			item.code, item.barcode, item.desc, item.price,
		)
		if err != nil {
			return err
		}
	}

	students := []struct {
		studentID, fullName, email string
	}{
		{"S001", "Somchai Jaidee", "somchai.j@school.ac.th"},
		{"S002", "Nattaya Sriwong", "nattaya.s@school.ac.th"},
		{"S003", "Pongpat Thanakit", "pongpat.t@school.ac.th"},
		{"S004", "Kanlaya Meechai", "kanlaya.m@school.ac.th"},
		{"S005", "Wichai Boonmee", "wichai.b@school.ac.th"},
		{"S006", "Siriporn Kongkae", "siriporn.k@school.ac.th"},
		{"S007", "Arthit Panyarat", "arthit.p@school.ac.th"},
		{"S008", "Malee Charoensuk", "malee.c@school.ac.th"},
		{"S009", "Teerawat Sukhon", "teerawat.s@school.ac.th"},
		{"S010", "Patcharee Limthong", "patcharee.l@school.ac.th"},
	}
	for _, s := range students {
		_, err := database.Exec(
			`INSERT OR IGNORE INTO students (student_id, full_name, email) VALUES (?, ?, ?)`,
			s.studentID, s.fullName, s.email,
		)
		if err != nil {
			return err
		}
	}
	return nil
}
