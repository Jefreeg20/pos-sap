package handlers

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"

	"pos-sap/sapb1"
)

type API struct {
	DB     *sql.DB
	Secret string
	B1     *sapb1.Client
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func calcLineTotal(qty, price, taxRate, discPct float64) (net, tax, total float64) {
	gross := qty * price
	disc := gross * (discPct / 100)
	base := gross - disc
	tax = base * (taxRate / 100)
	total = base + tax
	return round2(base), round2(tax), round2(total)
}
