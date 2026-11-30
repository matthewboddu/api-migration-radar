// This is a small fake "invoices" API.
// It has an old version (v1) and a new version (v2).
// The radar will sit in front of it and watch who calls v1.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

// invoiceV1 is the old shape. The amount is a plain number.
type invoiceV1 struct {
	ID       string  `json:"id"`
	Customer string  `json:"customer"`
	Amount   float64 `json:"amount"`
}

// invoiceV2 is the new shape. The amount is in cents and has a currency.
type invoiceV2 struct {
	ID          string `json:"id"`
	Customer    string `json:"customer"`
	AmountCents int    `json:"amountCents"`
	Currency    string `json:"currency"`
}

// Some fixed data, so the API needs no database.
var invoicesV1 = []invoiceV1{
	{ID: "inv-1", Customer: "acme", Amount: 120.50},
	{ID: "inv-2", Customer: "globex", Amount: 99.00},
}

var invoicesV2 = []invoiceV2{
	{ID: "inv-1", Customer: "acme", AmountCents: 12050, Currency: "CHF"},
	{ID: "inv-2", Customer: "globex", AmountCents: 9900, Currency: "CHF"},
}

// writeJSON sends a value back as JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

// notFound sends a JSON 404 error.
func notFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "invoice not found"})
}

// listV1 returns all invoices in the old shape.
func listV1(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, invoicesV1)
}

// getV1 returns one invoice in the old shape.
func getV1(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, inv := range invoicesV1 {
		if inv.ID == id {
			writeJSON(w, http.StatusOK, inv)
			return
		}
	}
	notFound(w)
}

// listV2 returns all invoices in the new shape.
func listV2(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, invoicesV2)
}

// getV2 returns one invoice in the new shape.
func getV2(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, inv := range invoicesV2 {
		if inv.ID == id {
			writeJSON(w, http.StatusOK, inv)
			return
		}
	}
	notFound(w)
}

// healthz tells callers that the API is running.
func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// newMux connects each URL to its handler.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/invoices", listV1)
	mux.HandleFunc("GET /v1/invoices/{id}", getV1)
	mux.HandleFunc("GET /v2/invoices", listV2)
	mux.HandleFunc("GET /v2/invoices/{id}", getV2)
	mux.HandleFunc("GET /healthz", healthz)
	return mux
}

func main() {
	// PORT is the port to listen on. The default is 9000.
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}
	log.Println("demo API listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, newMux()))
}
