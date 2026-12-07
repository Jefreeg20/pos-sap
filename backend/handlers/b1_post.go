package handlers

import (
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"pos-sap/sapb1"
)

// parseMixedRef espera "cash:12.50|card:7.50" (orden flexible).
func parseMixedRef(ref string) (cash, card float64, ok bool) {
	for _, part := range strings.Split(ref, "|") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(strings.ToLower(part), "cash:"):
			cash, _ = strconv.ParseFloat(strings.TrimSpace(part[5:]), 64)
		case strings.HasPrefix(strings.ToLower(part), "card:"):
			card, _ = strconv.ParseFloat(strings.TrimSpace(part[5:]), 64)
		}
	}
	return cash, card, cash > 0 && card > 0
}

func (a *API) pushInvoiceToB1(docID int) {
	if a.B1 == nil {
		return
	}
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		return
	}

	var cardCode, remarks, docNumber, whCode string
	var docDate time.Time
	err := a.DB.QueryRow(`
		SELECT c.card_code, IFNULL(d.remarks,''), d.doc_number, d.doc_date, IFNULL(w.sap_whs_code, w.code)
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		JOIN warehouses w ON w.id = d.warehouse_id
		WHERE d.id=?`, docID).Scan(&cardCode, &remarks, &docNumber, &docDate, &whCode)
	if err != nil {
		return
	}

	var baseType, baseEntry sql.NullInt64
	_ = a.DB.QueryRow(`SELECT sap_base_type, sap_base_entry FROM documents WHERE id=?`, docID).
		Scan(&baseType, &baseEntry)

	rows, err := a.DB.Query(`
		SELECT p.sku, dl.quantity, dl.unit_price, dl.discount_pct, dl.sap_base_line
		FROM document_lines dl JOIN products p ON p.id = dl.product_id
		WHERE dl.document_id=? ORDER BY dl.line_num`, docID)
	if err != nil {
		a.markDocSync(docID, 0, 0, "error", err.Error())
		return
	}
	defer rows.Close()
	var lines []sapb1.DocLineIn
	for rows.Next() {
		var l sapb1.DocLineIn
		var baseLine sql.NullInt64
		_ = rows.Scan(&l.ItemCode, &l.Quantity, &l.UnitPrice, &l.Discount, &baseLine)
		l.Warehouse = whCode
		if baseType.Valid && baseEntry.Valid && baseType.Int64 > 0 && baseEntry.Int64 > 0 {
			l.BaseType = int(baseType.Int64)
			l.BaseEntry = int(baseEntry.Int64)
			if baseLine.Valid {
				l.BaseLine = int(baseLine.Int64)
			}
		}
		lines = append(lines, l)
	}

	posted, err := a.B1.PostInvoice(sapb1.InvoiceIn{
		CardCode: cardCode, Comments: remarks + " / POS " + docNumber,
		DocDate: docDate, NumAtCard: docNumber, Lines: lines,
	})
	if err != nil {
		a.markDocSync(docID, 0, 0, "error", err.Error())
		a.logB1("post_invoice", fmt.Sprintf("%s: %v", docNumber, err), false)
		return
	}
	a.markDocSync(docID, posted.DocEntry, posted.DocNum, "synced", "")
	a.logB1("post_invoice", fmt.Sprintf("%s → B1 DocEntry %d / DocNum %d", docNumber, posted.DocEntry, posted.DocNum), true)
}

func (a *API) pushCreditNoteToB1(docID int) {
	if a.B1 == nil {
		return
	}
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		return
	}

	var cardCode, remarks, docNumber, whCode string
	var docDate time.Time
	var baseDocID sql.NullInt64
	var baseEntry sql.NullInt64
	err := a.DB.QueryRow(`
		SELECT c.card_code, IFNULL(d.remarks,''), d.doc_number, d.doc_date, IFNULL(w.sap_whs_code, w.code),
		       d.base_doc_id, b.sap_doc_entry
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		JOIN warehouses w ON w.id = d.warehouse_id
		LEFT JOIN documents b ON b.id = d.base_doc_id
		WHERE d.id=?`, docID).Scan(&cardCode, &remarks, &docNumber, &docDate, &whCode, &baseDocID, &baseEntry)
	if err != nil {
		return
	}

	rows, err := a.DB.Query(`
		SELECT p.sku, dl.quantity, dl.unit_price, dl.discount_pct
		FROM document_lines dl JOIN products p ON p.id = dl.product_id
		WHERE dl.document_id=? ORDER BY dl.line_num`, docID)
	if err != nil {
		a.markDocSync(docID, 0, 0, "error", err.Error())
		return
	}
	defer rows.Close()
	var lines []sapb1.DocLineIn
	for rows.Next() {
		var l sapb1.DocLineIn
		_ = rows.Scan(&l.ItemCode, &l.Quantity, &l.UnitPrice, &l.Discount)
		l.Warehouse = whCode
		lines = append(lines, l)
	}

	base := 0
	if baseEntry.Valid {
		base = int(baseEntry.Int64)
	}
	posted, err := a.B1.PostCreditNote(sapb1.InvoiceIn{
		CardCode: cardCode, Comments: remarks + " / POS " + docNumber,
		DocDate: docDate, NumAtCard: docNumber, Lines: lines,
	}, base)
	if err != nil {
		a.markDocSync(docID, 0, 0, "error", err.Error())
		a.logB1("post_credit_note", fmt.Sprintf("%s: %v", docNumber, err), false)
		return
	}
	a.markDocSync(docID, posted.DocEntry, posted.DocNum, "synced", "")
	a.logB1("post_credit_note", fmt.Sprintf("%s → B1 DocEntry %d", docNumber, posted.DocEntry), true)
}

func (a *API) pushPaymentToB1(payID int) {
	if a.B1 == nil {
		return
	}
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		return
	}

	var cardCode, method, payNum, ref string
	var amount float64
	var payDate time.Time
	var docID sql.NullInt64
	err := a.DB.QueryRow(`
		SELECT c.card_code, p.payment_method, p.amount, p.payment_date, p.payment_number, IFNULL(p.reference,''),
		       p.document_id
		FROM payments p
		JOIN customers c ON c.id = p.customer_id
		WHERE p.id=?`, payID).Scan(&cardCode, &method, &amount, &payDate, &payNum, &ref, &docID)
	if err != nil {
		return
	}

	// Esperar DocEntry de la factura deudor en SAP (para aplicar el pago)
	invoiceEntry := 0
	if docID.Valid {
		for i := 0; i < 20; i++ {
			var entry sql.NullInt64
			var status sql.NullString
			_ = a.DB.QueryRow(`SELECT sap_doc_entry, sap_sync_status FROM documents WHERE id=?`, docID.Int64).
				Scan(&entry, &status)
			if entry.Valid && entry.Int64 > 0 {
				invoiceEntry = int(entry.Int64)
				break
			}
			if status.Valid && status.String == "error" {
				msg := "factura SAP no sincronizada; pago no enviado"
				_, _ = a.DB.Exec(`UPDATE payments SET sap_sync_status='error', sap_sync_error=? WHERE id=?`, msg, payID)
				a.logB1("post_payment", fmt.Sprintf("%s: %s", payNum, msg), false)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
		if invoiceEntry == 0 {
			msg := "timeout esperando DocEntry de factura SAP"
			_, _ = a.DB.Exec(`UPDATE payments SET sap_sync_status='error', sap_sync_error=? WHERE id=?`, msg, payID)
			a.logB1("post_payment", fmt.Sprintf("%s: %s", payNum, msg), false)
			return
		}
	}

	// Usar DocTotal de SAP para que el pago cierre exactamente la factura (evita saldos por IVA distinto)
	if invoiceEntry > 0 {
		if docTotal, err := a.B1.GetInvoiceDocTotal(invoiceEntry); err == nil && docTotal > 0 {
			amount = docTotal
		}
	}

	in := sapb1.PaymentIn{
		CardCode: cardCode, DocDate: payDate, InvoiceTotal: amount, TransferRef: ref,
		InvoiceDocEntry: invoiceEntry,
	}
	// Medio de pago → campos Service Layer IncomingPayments
	// CashAccount se resuelve en PostIncomingPayment según moneda del SN
	switch method {
	case "card":
		in.CreditSum = amount
		in.CreditAcct = a.B1.AccountForMethod("card")
	case "transfer":
		in.TransferSum = amount
		in.TransferAcct = a.B1.AccountForMethod("transfer")
	case "mixed":
		cashPart, cardPart, ok := parseMixedRef(ref)
		if !ok {
			msg := "pago mixto sin desglose cash:X|card:Y"
			_, _ = a.DB.Exec(`UPDATE payments SET sap_sync_status='error', sap_sync_error=? WHERE id=?`, msg, payID)
			a.logB1("post_payment", fmt.Sprintf("%s: %s", payNum, msg), false)
			return
		}
		local := cashPart + cardPart
		if local > 0 && math.Abs(local-amount) > 0.01 {
			cashPart = round2(amount * (cashPart / local))
			cardPart = round2(amount - cashPart)
		}
		in.CashSum = cashPart
		in.CreditSum = cardPart
		in.CreditAcct = a.B1.AccountForMethod("card")
		in.TransferRef = "" // referencia tarjeta no aplica como transfer
	default: // cash / other
		in.CashSum = amount
	}

	posted, err := a.B1.PostIncomingPayment(in)
	if err != nil {
		_, _ = a.DB.Exec(`UPDATE payments SET sap_sync_status='error', sap_sync_error=? WHERE id=?`, err.Error(), payID)
		a.logB1("post_payment", fmt.Sprintf("%s (%s): %v", payNum, method, err), false)
		return
	}
	_, _ = a.DB.Exec(`UPDATE payments SET sap_doc_entry=?, sap_doc_num=?, sap_sync_status='synced', sap_sync_error=NULL WHERE id=?`,
		posted.DocEntry, posted.DocNum, payID)
	a.logB1("post_payment", fmt.Sprintf("%s → IncomingPayment DocEntry %d · medio %s · factura SAP %d", payNum, posted.DocEntry, method, invoiceEntry), true)
}

func (a *API) pushInventoryOpeningToB1(openID int, lines []sapb1.DocLineIn) {
	if a.B1 == nil {
		return
	}
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		return
	}
	for i := range lines {
		if lines[i].Warehouse == "" {
			lines[i].Warehouse = a.B1.Warehouse()
		}
	}
	posted, err := a.B1.PostGoodsReceipt("Apertura inventario POS", lines)
	if err != nil {
		_, _ = a.DB.Exec(`UPDATE inventory_openings SET sap_sync_status='error', sap_sync_error=? WHERE id=?`, err.Error(), openID)
		a.logB1("post_inv_opening", err.Error(), false)
		return
	}
	_, _ = a.DB.Exec(`UPDATE inventory_openings SET sap_doc_entry=?, sap_sync_status='synced', sap_sync_error=NULL WHERE id=?`,
		posted.DocEntry, openID)
	a.logB1("post_inv_opening", fmt.Sprintf("DocEntry %d", posted.DocEntry), true)
}

// HumanizeB1Error traduce errores frecuentes de Service Layer a mensaje de ticket/POS.
func HumanizeB1Error(raw string) string {
	low := strings.ToLower(raw)
	switch {
	case strings.Contains(low, "serie/lote") || strings.Contains(low, "serial") || strings.Contains(low, "batch") || strings.Contains(low, "números de serie") || strings.Contains(low, "numeros de serie"):
		return "Un artículo del ticket exige número de serie o lote en SAP. Venda solo productos sin serie/lote (ej. C00011). Sincronice el catálogo para ocultarlos."
	case strings.Contains(low, "requiere número de serie") || strings.Contains(low, "requiere número de lote"):
		return raw
	case strings.Contains(low, "cardcode") || strings.Contains(low, "código sn"):
		return "Cliente no válido en SAP. Elija un socio de negocio sincronizado (ej. C20000)."
	case strings.Contains(low, "falta el número de artículo"):
		return "Hay una línea sin código de artículo SAP. Vuelva a sincronizar productos."
	default:
		if raw == "" {
			return "No se pudo obtener DocNum en SAP."
		}
		return raw
	}
}

func (a *API) ResyncDocument(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	if id <= 0 {
		writeError(w, 400, "ID inválido")
		return
	}
	var docType, syncStatus string
	var entry sql.NullInt64
	err := a.DB.QueryRow(`SELECT doc_type, IFNULL(sap_sync_status,''), sap_doc_entry FROM documents WHERE id=?`, id).
		Scan(&docType, &syncStatus, &entry)
	if err != nil {
		writeError(w, 404, "Documento no encontrado")
		return
	}
	if entry.Valid && entry.Int64 > 0 {
		doc, err := a.loadDocument(id)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]interface{}{"document": doc, "message": "Ya tiene DocNum SAP"})
		return
	}
	switch docType {
	case "invoice":
		a.pushInvoiceToB1(id)
		// Reintentar pago asociado si existe
		var payID sql.NullInt64
		_ = a.DB.QueryRow(`SELECT id FROM payments WHERE document_id=? ORDER BY id DESC LIMIT 1`, id).Scan(&payID)
		if payID.Valid {
			a.pushPaymentToB1(int(payID.Int64))
		}
	case "credit_note":
		a.pushCreditNoteToB1(id)
	default:
		writeError(w, 400, "Tipo de documento no reenviable")
		return
	}
	doc, err := a.loadDocument(id)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	msg := "Reenviado a SAP"
	if doc.SapSyncStatus == "error" {
		msg = HumanizeB1Error(doc.SapSyncError)
	} else if doc.SapDocNum != nil {
		msg = fmt.Sprintf("DocNum SAP %d", *doc.SapDocNum)
	}
	writeJSON(w, 200, map[string]interface{}{"document": doc, "message": msg})
}

func (a *API) markDocSync(id, entry, num int, status, errMsg string) {
	if status == "error" {
		errMsg = HumanizeB1Error(errMsg)
	}
	_, _ = a.DB.Exec(`UPDATE documents SET sap_doc_entry=?, sap_doc_num=?, sap_sync_status=?, sap_sync_error=? WHERE id=?`,
		nullInt(entry), nullInt(num), status, nullStr(errMsg), id)
}

func nullInt(v int) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
