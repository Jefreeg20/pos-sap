package database

import (
	"database/sql"
	"fmt"
	"log"
)

// ApplyB1EnvSettings persiste settings de Service Layer en BD.
func ApplyB1EnvSettings(db *sql.DB, enabled bool, baseURL, company, user, pass, whs, cash, card, transfer, tax string, insecure bool, lang int) {
	if baseURL == "" || company == "" || user == "" {
		return
	}
	en, insec := 0, 0
	if enabled {
		en = 1
	}
	if insecure {
		insec = 1
	}
	if cash == "" {
		cash = "1-1-010-10-001"
	}
	if tax == "" || tax == "IGV" {
		tax = "IVA"
	}
	err := UpsertB1Settings(db, en, baseURL, company, user, pass, whs, cash, card, transfer, tax, insec, lang)
	if err != nil {
		log.Println("bootstrap B1 settings:", err)
		return
	}
	// Asegurar TaxCode Chile aunque settings previos tengan vacío/IGV
	_, _ = db.Exec(`UPDATE b1_settings SET tax_code='IVA' WHERE id=1 AND (tax_code IS NULL OR tax_code='' OR tax_code='IGV')`)
	fmt.Printf("✓ SAP B1 SL configurado: %s / %s (%s) caja=%s tax=%s\n", baseURL, company, user, cash, tax)
}
