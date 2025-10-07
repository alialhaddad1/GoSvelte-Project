package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/rs/cors"
	_ "modernc.org/sqlite"
)

type Transaction struct {
	ID           int       `json:"id"`
	BusinessName string    `json:"business_name"`
	CustomerName string    `json:"customer_name"`
	Date         time.Time `json:"date"`
	Items        []Item    `json:"items"`
	Total        float64   `json:"total"`
}

type Item struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite", "./receipts.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/transactions", handleTransactions)
	mux.HandleFunc("/api/transactions/", handleTransactionByID)
	mux.HandleFunc("/api/pdf/", handleGeneratePDF)

	handler := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:8080"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	}).Handler(mux)

	fmt.Println("Server starting on http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", handler))
}

func initDB() {
	query := `
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		business_name TEXT NOT NULL,
		customer_name TEXT NOT NULL,
		date DATETIME NOT NULL,
		total REAL NOT NULL
	);

	CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transaction_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		price REAL NOT NULL,
		FOREIGN KEY (transaction_id) REFERENCES transactions(id)
	);
	`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

func handleTransactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getTransactions(w, r)
	case "POST":
		createTransaction(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getTransactions(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, business_name, customer_name, date, total FROM transactions ORDER BY date DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		var dateStr string
		err := rows.Scan(&t.ID, &t.BusinessName, &t.CustomerName, &dateStr, &t.Total)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		t.Date, _ = time.Parse("2006-01-02 15:04:05", dateStr)

		// Get items for this transaction
		itemRows, err := db.Query("SELECT name, quantity, price FROM items WHERE transaction_id = ?", t.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var items []Item
		for itemRows.Next() {
			var item Item
			itemRows.Scan(&item.Name, &item.Quantity, &item.Price)
			items = append(items, item)
		}
		itemRows.Close()
		t.Items = items

		transactions = append(transactions, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

func createTransaction(w http.ResponseWriter, r *http.Request) {
	var t Transaction
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	t.Date = time.Now()

	// Calculate total
	t.Total = 0
	for _, item := range t.Items {
		t.Total += item.Price * float64(item.Quantity)
	}

	// Insert transaction
	result, err := db.Exec(
		"INSERT INTO transactions (business_name, customer_name, date, total) VALUES (?, ?, ?, ?)",
		t.BusinessName, t.CustomerName, t.Date.Format("2006-01-02 15:04:05"), t.Total,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	t.ID = int(id)

	// Insert items
	for _, item := range t.Items {
		_, err := db.Exec(
			"INSERT INTO items (transaction_id, name, quantity, price) VALUES (?, ?, ?, ?)",
			t.ID, item.Name, item.Quantity, item.Price,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func handleTransactionByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/transactions/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var t Transaction
	var dateStr string
	err = db.QueryRow("SELECT id, business_name, customer_name, date, total FROM transactions WHERE id = ?", id).
		Scan(&t.ID, &t.BusinessName, &t.CustomerName, &dateStr, &t.Total)
	if err != nil {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}

	t.Date, _ = time.Parse("2006-01-02 15:04:05", dateStr)

	// Get items
	rows, err := db.Query("SELECT name, quantity, price FROM items WHERE transaction_id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		rows.Scan(&item.Name, &item.Quantity, &item.Price)
		items = append(items, item)
	}
	t.Items = items

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func handleGeneratePDF(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/pdf/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var t Transaction
	var dateStr string
	err = db.QueryRow("SELECT id, business_name, customer_name, date, total FROM transactions WHERE id = ?", id).
		Scan(&t.ID, &t.BusinessName, &t.CustomerName, &dateStr, &t.Total)
	if err != nil {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}

	t.Date, _ = time.Parse("2006-01-02 15:04:05", dateStr)

	// Get items
	rows, err := db.Query("SELECT name, quantity, price FROM items WHERE transaction_id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		rows.Scan(&item.Name, &item.Quantity, &item.Price)
		items = append(items, item)
	}
	t.Items = items

	// Generate PDF
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Title
	pdf.SetFont("Arial", "B", 20)
	pdf.Cell(0, 10, "RECEIPT")
	pdf.Ln(12)

	// Business name
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, t.BusinessName)
	pdf.Ln(10)

	// Date and customer
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(0, 6, "Date: "+t.Date.Format("2006-01-02 15:04:05"))
	pdf.Ln(6)
	pdf.Cell(0, 6, "Customer: "+t.CustomerName)
	pdf.Ln(10)

	// Line separator
	pdf.SetLineWidth(0.5)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(8)

	// Items header
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(80, 6, "Item")
	pdf.Cell(30, 6, "Quantity")
	pdf.Cell(40, 6, "Price")
	pdf.Cell(40, 6, "Subtotal")
	pdf.Ln(8)

	// Items
	pdf.SetFont("Arial", "", 10)
	for _, item := range t.Items {
		pdf.Cell(80, 6, item.Name)
		pdf.Cell(30, 6, strconv.Itoa(item.Quantity))
		pdf.Cell(40, 6, fmt.Sprintf("$%.2f", item.Price))
		pdf.Cell(40, 6, fmt.Sprintf("$%.2f", item.Price*float64(item.Quantity)))
		pdf.Ln(6)
	}

	// Line separator
	pdf.Ln(4)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(8)

	// Total
	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(150, 8, "TOTAL:")
	pdf.Cell(40, 8, fmt.Sprintf("$%.2f", t.Total))

	// Footer
	pdf.Ln(20)
	pdf.SetFont("Arial", "I", 8)
	pdf.Cell(0, 6, "Thank you for your business!")

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=receipt_%d.pdf", t.ID))

	err = pdf.Output(w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
