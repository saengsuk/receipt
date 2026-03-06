package main

import (
	"embed"
	"encoding/base64"
	"flag"
	"io/fs"
	"log"
	"net/http"

	"receipt/internal/db"
	"receipt/internal/handler"
	"receipt/internal/pdf"
	"receipt/internal/session"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//go:embed static
var staticFiles embed.FS

func main() {
	dbPath := flag.String("db", "receipt.db", "path to SQLite database file")
	addr := flag.String("addr", ":8080", "listen address")
	seedDB := flag.Bool("seed", false, "seed database with sample items")
	flag.Parse()

	database, err := db.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if *seedDB {
		if err := db.Seed(database); err != nil {
			log.Fatalf("seed db: %v", err)
		}
		log.Println("database seeded")
	}

	// Precompute logo data URI for PDF embedding
	logoBytes, err := staticFiles.ReadFile("static/logo.png")
	if err != nil {
		log.Printf("warning: could not read static/logo.png: %v", err)
	}
	logoDataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(logoBytes)

	h := &handler.Handler{
		Items:       db.NewItemRepository(database),
		Students:    db.NewStudentRepository(database),
		Receipts:    db.NewReceiptRepository(database),
		Stock:       db.NewStockRepository(database),
		Sessions:    session.NewStore(),
		LogoDataURI: logoDataURI,
		PDF:         pdf.Generate,
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Static files
	staticFS, _ := fs.Sub(staticFiles, "static")
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Staff (POS) routes
	r.Get("/", h.Index)
	r.Post("/cart/add", h.AddToCart)
	r.Post("/cart/update/{code}", h.UpdateCartItem)
	r.Delete("/cart/remove/{code}", h.RemoveCartItem)
	r.Post("/student/lookup", h.LookupStudent)
	r.Post("/receipt", h.CreateReceipt)
	r.Get("/receipt/{id}/pdf", h.DownloadReceiptPDF)

	// Admin routes (Nginx handles HTTP basic auth)
	r.Route("/admin", func(r chi.Router) {
		r.Get("/receipts", h.AdminReceipts)
		r.Get("/receipts/{id}/pdf", h.DownloadReceiptPDF)

		r.Get("/items", h.AdminItems)
		r.Post("/items", h.CreateItem)
		r.Get("/items/{id}/edit", h.GetItemEditRow)
		r.Get("/items/{id}/row", h.GetItemRow)
		r.Patch("/items/{id}", h.UpdateItem)
		r.Patch("/items/{id}/toggle", h.ToggleItem)
		r.Delete("/items/{id}", h.DeleteItem)
		r.Post("/items/import", h.ImportItems)

		r.Get("/students", h.AdminStudents)
		r.Post("/students", h.CreateStudent)
		r.Get("/students/{id}/edit", h.GetStudentEditRow)
		r.Get("/students/{id}/row", h.GetStudentRow)
		r.Patch("/students/{id}", h.UpdateStudent)
		r.Delete("/students/{id}", h.DeleteStudent)
		r.Post("/students/import", h.ImportStudents)

		r.Get("/stock", h.AdminStock)
		r.Post("/stock/restock", h.AdminRestock)
		r.Post("/stock/swap", h.AdminSwap)
		r.Get("/stock/{item_id}/movements", h.AdminStockMovements)
	})

	log.Printf("listening on %s", *addr)
	if err := http.ListenAndServe(*addr, r); err != nil {
		log.Fatal(err)
	}
}
