package handlers

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"pos-sap/sapb1"
)

// ListB1SalesDocs GET /b1/sales-docs?type=order|quotation&q=
func (a *API) ListB1SalesDocs(w http.ResponseWriter, r *http.Request) {
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		writeError(w, 400, "Integración SAP B1 deshabilitada")
		return
	}
	docType := sapb1.NormalizeSalesDocType(r.URL.Query().Get("type"))
	if docType == "" {
		docType = "order"
	}
	q := r.URL.Query().Get("q")
	status := r.URL.Query().Get("status") // open | closed | all
	if status == "" {
		status = "open"
	}
	list, err := a.B1.SearchSalesDocs(docType, q, status)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

// GetB1SalesDoc GET /b1/sales-docs/{type}/{entry}
// Devuelve cabecera + líneas mapeadas a productos POS (productId).
func (a *API) GetB1SalesDoc(w http.ResponseWriter, r *http.Request) {
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		writeError(w, 400, "Integración SAP B1 deshabilitada")
		return
	}
	vars := mux.Vars(r)
	docType := sapb1.NormalizeSalesDocType(vars["type"])
	entry, _ := strconv.Atoi(vars["entry"])
	if docType == "" || entry <= 0 {
		writeError(w, 400, "type y entry inválidos")
		return
	}
	detail, err := a.B1.GetSalesDoc(docType, entry)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	// Se puede consultar cerrado; al traer al carrito solo sirven líneas con cantidad abierta

	// Cliente local
	var customerID int
	var cardName string
	_ = a.DB.QueryRow(`SELECT id, card_name FROM customers WHERE card_code=? AND active=1`, detail.CardCode).
		Scan(&customerID, &cardName)
	if customerID == 0 {
		writeError(w, 400, "Cliente "+detail.CardCode+" no está en el POS. Sincronice clientes.")
		return
	}

	type lineOut struct {
		sapb1.SalesDocLine
		ProductID int     `json:"productId"`
		TaxRate   float64 `json:"taxRate"`
		SkipReason string `json:"skipReason,omitempty"`
	}
	mapped := make([]lineOut, 0, len(detail.Lines))
	skipped := 0
	for _, l := range detail.Lines {
		var pid int
		var taxRate float64
		var name string
		err := a.DB.QueryRow(`SELECT id, tax_rate, name FROM products WHERE sku=? AND active=1`, l.ItemCode).
			Scan(&pid, &taxRate, &name)
		lo := lineOut{SalesDocLine: l, TaxRate: 19}
		if err != nil || pid == 0 {
			lo.SkipReason = "artículo no disponible en POS (serie/lote u oculto)"
			skipped++
			mapped = append(mapped, lo)
			continue
		}
		if lo.Description == "" {
			lo.Description = name
		}
		lo.ProductID = pid
		lo.TaxRate = taxRate
		mapped = append(mapped, lo)
	}

	usable := 0
	for _, l := range mapped {
		if l.ProductID > 0 {
			usable++
		}
	}
	if usable == 0 {
		writeError(w, 400, "Ninguna línea abierta es facturable en el POS")
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"docType":    detail.DocType,
		"docEntry":   detail.DocEntry,
		"docNum":     detail.DocNum,
		"baseType":   detail.BaseType,
		"cardCode":   detail.CardCode,
		"cardName":   detail.CardName,
		"docDate":    detail.DocDate,
		"docTotal":   detail.DocTotal,
		"status":     detail.Status,
		"customerId": customerID,
		"customer": map[string]interface{}{
			"id": customerID, "cardCode": detail.CardCode, "cardName": detail.CardName,
		},
		"lines":   mapped,
		"skipped": skipped,
	})
}
