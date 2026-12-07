package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"pos-sap/database"
	"pos-sap/middleware"
	"pos-sap/models"
	"pos-sap/sapb1"
)

func (a *API) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	var req models.CreateInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	if req.CustomerID == 0 || len(req.Lines) == 0 {
		writeError(w, 400, "Cliente y líneas son obligatorios")
		return
	}
	if req.WarehouseID == 0 {
		req.WarehouseID = 1
	}

	tx, err := a.DB.Begin()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	docNum, err := database.NextDocNumber(tx, "invoice")
	if err != nil {
		writeError(w, 500, "Secuencia factura: "+err.Error())
		return
	}

	var subtotal, taxAmt, discAmt, total float64
	type computedLine struct {
		models.DocumentLine
		net float64
		tax float64
	}
	var lines []computedLine
	for i, l := range req.Lines {
		if l.Quantity <= 0 || l.ProductID == 0 {
			writeError(w, 400, "Línea inválida")
			return
		}
		var name, sku string
		var price, taxRate float64
		err := tx.QueryRow(`SELECT name, unit_price, tax_rate, sku FROM products WHERE id=? AND active=1`, l.ProductID).
			Scan(&name, &price, &taxRate, &sku)
		if err != nil {
			writeError(w, 400, "Producto no encontrado o no apto para POS (serie/lote)")
			return
		}
		// Bloquear venta local si SAP exige serie/lote (evita ticket "Sin DocNum")
		if a.B1 != nil && a.B1.Enabled() {
			a.B1.UpdateSettings(a.loadB1SettingsFromDB())
			if need, kind, errChk := a.B1.ItemRequiresSerialOrBatch(sku); errChk == nil && need {
				_, _ = a.DB.Exec(`UPDATE products SET active=0 WHERE sku=?`, sku)
				writeError(w, 400, "Artículo "+sku+" requiere número de "+kind+" en SAP. El POS no gestiona serie/lote; elíjalo de nuevo tras sincronizar.")
				return
			}
		}
		if l.UnitPrice > 0 {
			price = l.UnitPrice
		}
		if l.TaxRate > 0 {
			taxRate = l.TaxRate
		}
		if l.Description == "" {
			l.Description = name
		}
		net, tax, lineTotal := calcLineTotal(l.Quantity, price, taxRate, l.DiscountPct)
		subtotal += net
		taxAmt += tax
		discAmt += round2(l.Quantity * price * (l.DiscountPct / 100))
		total += lineTotal
		cl := computedLine{DocumentLine: models.DocumentLine{
			LineNum: i + 1, ProductID: l.ProductID, Description: l.Description,
			Quantity: l.Quantity, UnitPrice: price, TaxRate: taxRate,
			DiscountPct: l.DiscountPct, LineTotal: lineTotal,
			SapBaseLine: l.SapBaseLine,
		}, net: net, tax: tax}
		lines = append(lines, cl)

		// Validar y descontar stock
		var stock float64
		err = tx.QueryRow(database.SQL(`SELECT quantity FROM inventory WHERE warehouse_id=? AND product_id=? FOR UPDATE`),
			req.WarehouseID, l.ProductID).Scan(&stock)
		if err == sql.ErrNoRows {
			writeError(w, 400, "Sin stock para: "+name)
			return
		}
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if stock < l.Quantity {
			writeError(w, 400, "Stock insuficiente: "+name)
			return
		}
		_, err = tx.Exec(`UPDATE inventory SET quantity = quantity - ? WHERE warehouse_id=? AND product_id=?`,
			l.Quantity, req.WarehouseID, l.ProductID)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
	}

	subtotal, taxAmt, discAmt, total = round2(subtotal), round2(taxAmt), round2(discAmt), round2(total)
	status := "open"
	paid := 0.0
	balance := total

	var sessionID interface{}
	if req.CashSessionID != nil {
		sessionID = *req.CashSessionID
	}

	baseType := 0
	switch sapb1.NormalizeSalesDocType(req.BaseSapType) {
	case "order":
		baseType = sapb1.ObjSalesOrder
	case "quotation":
		baseType = sapb1.ObjSalesQuotation
	}
	if baseType > 0 && req.BaseSapEntry <= 0 {
		writeError(w, 400, "baseSapEntry requerido para relacionar pedido/cotización")
		return
	}
	remarks := req.Remarks
	if baseType > 0 && req.BaseSapNum > 0 {
		label := "Pedido"
		if baseType == sapb1.ObjSalesQuotation {
			label = "Cotización"
		}
		if remarks == "" {
			remarks = label + " SAP " + strconv.Itoa(req.BaseSapNum)
		} else {
			remarks = remarks + " / " + label + " SAP " + strconv.Itoa(req.BaseSapNum)
		}
	}

	res, err := tx.Exec(`
		INSERT INTO documents (doc_type, doc_number, customer_id, store_id, warehouse_id, cash_session_id, user_id,
			status, subtotal, tax_amount, discount_amount, total, paid_amount, balance, remarks, doc_date,
			sap_base_type, sap_base_entry, sap_base_num)
		VALUES ('invoice',?,?,1,?,?,?, ?,?,?,?,?,?,?,?,?, ?,?,?)`,
		docNum, req.CustomerID, req.WarehouseID, sessionID, u.ID,
		status, subtotal, taxAmt, discAmt, total, paid, balance, remarks, time.Now(),
		nullInt(baseType), nullInt(req.BaseSapEntry), nullInt(req.BaseSapNum))
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	docID, _ := res.LastInsertId()

	for _, l := range lines {
		baseLine := interface{}(nil)
		if l.SapBaseLine != nil {
			baseLine = *l.SapBaseLine
		}
		_, err = tx.Exec(`INSERT INTO document_lines (document_id, line_num, product_id, description, quantity, unit_price, tax_rate, discount_pct, line_total, sap_base_line)
			VALUES (?,?,?,?,?,?,?,?,?,?)`,
			docID, l.LineNum, l.ProductID, l.Description, l.Quantity, l.UnitPrice, l.TaxRate, l.DiscountPct, l.LineTotal, baseLine)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
	}

	_, _ = tx.Exec(`UPDATE customers SET balance = balance + ? WHERE id=?`, total, req.CustomerID)

	var payment *models.Payment
	if req.Payment != nil && req.Payment.ReceivedAmount > 0 {
		payAmt := total
		change := round2(req.Payment.ReceivedAmount - payAmt)
		if change < 0 {
			writeError(w, 400, "Monto recibido insuficiente")
			return
		}
		payNum, err := database.NextDocNumber(tx, "payment")
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		method := req.Payment.PaymentMethod
		if method == "" {
			method = "cash"
		}
		pres, err := tx.Exec(`
			INSERT INTO payments (payment_number, customer_id, document_id, cash_session_id, user_id,
				payment_method, amount, received_amount, change_amount, reference, payment_date)
			VALUES (?,?,?,?,?, ?,?,?,?,?,?)`,
			payNum, req.CustomerID, docID, sessionID, u.ID,
			method, payAmt, req.Payment.ReceivedAmount, change, req.Payment.Reference, time.Now())
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		payID, _ := pres.LastInsertId()
		_, _ = tx.Exec(`UPDATE documents SET status='paid', paid_amount=?, balance=0 WHERE id=?`, payAmt, docID)
		_, _ = tx.Exec(`UPDATE customers SET balance = balance - ? WHERE id=?`, payAmt, req.CustomerID)
		if req.CashSessionID != nil {
			cashAmt := 0.0
			switch method {
			case "cash":
				cashAmt = payAmt
			case "mixed":
				if c, _, ok := parseMixedRef(req.Payment.Reference); ok {
					cashAmt = c
				}
			}
			if cashAmt > 0 {
				_, _ = tx.Exec(`INSERT INTO cash_movements (cash_session_id, movement_type, amount, description, reference_id, created_at)
					VALUES (?,'sale',?,?,?,?)`, *req.CashSessionID, cashAmt, "Venta "+docNum, payID, time.Now())
			}
		}
		payment = &models.Payment{
			ID: int(payID), PaymentNumber: payNum, CustomerID: req.CustomerID, DocumentID: intPtr(int(docID)),
			UserID: u.ID, PaymentMethod: method, Amount: payAmt,
			ReceivedAmount: req.Payment.ReceivedAmount, ChangeAmount: change, PaymentDate: time.Now(),
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, 500, err.Error())
		return
	}

	// Sync directo a Service Layer antes de responder (DocNum listo para el ticket)
	a.pushInvoiceToB1(int(docID))
	if payment != nil {
		a.pushPaymentToB1(payment.ID)
	}

	doc, err := a.loadDocument(int(docID))
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]interface{}{"document": doc, "payment": payment})
}

func (a *API) CreateCreditNote(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	var req models.CreateCreditNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	if req.BaseDocID == 0 {
		writeError(w, 400, "Indique la factura origen")
		return
	}

	tx, err := a.DB.Begin()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	var custID, whID int
	var baseStatus, baseNum string
	var baseTotal float64
	err = tx.QueryRow(`SELECT customer_id, warehouse_id, status, doc_number, total FROM documents WHERE id=? AND doc_type='invoice'`,
		req.BaseDocID).Scan(&custID, &whID, &baseStatus, &baseNum, &baseTotal)
	if err != nil {
		writeError(w, 404, "Factura no encontrada")
		return
	}
	if baseStatus == "cancelled" || baseStatus == "credited" {
		writeError(w, 409, "La factura ya no admite devolución")
		return
	}

	// Si no envían líneas, devolver todas
	if len(req.Lines) == 0 {
		rows, err := tx.Query(`SELECT product_id, description, quantity, unit_price, tax_rate, discount_pct FROM document_lines WHERE document_id=?`, req.BaseDocID)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		for rows.Next() {
			var l models.DocumentLine
			_ = rows.Scan(&l.ProductID, &l.Description, &l.Quantity, &l.UnitPrice, &l.TaxRate, &l.DiscountPct)
			req.Lines = append(req.Lines, l)
		}
		rows.Close()
	}

	docNum, err := database.NextDocNumber(tx, "credit_note")
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}

	var subtotal, taxAmt, discAmt, total float64
	for i, l := range req.Lines {
		net, tax, lineTotal := calcLineTotal(l.Quantity, l.UnitPrice, l.TaxRate, l.DiscountPct)
		subtotal += net
		taxAmt += tax
		discAmt += round2(l.Quantity * l.UnitPrice * (l.DiscountPct / 100))
		total += lineTotal
		req.Lines[i].LineNum = i + 1
		req.Lines[i].LineTotal = lineTotal

		if err = database.UpsertInventory(tx, whID, l.ProductID, l.Quantity, "add"); err != nil {
			writeError(w, 500, err.Error())
			return
		}
	}
	subtotal, taxAmt, discAmt, total = round2(subtotal), round2(taxAmt), round2(discAmt), round2(total)

	var sessionID interface{}
	if req.CashSessionID != nil {
		sessionID = *req.CashSessionID
	}

	res, err := tx.Exec(`
		INSERT INTO documents (doc_type, doc_number, customer_id, store_id, warehouse_id, cash_session_id, user_id,
			status, subtotal, tax_amount, discount_amount, total, paid_amount, balance, base_doc_id, remarks, doc_date)
		VALUES ('credit_note',?,?,1,?,?,?, 'paid',?,?,?,?,?,?,?,?,?)`,
		docNum, custID, whID, sessionID, u.ID,
		subtotal, taxAmt, discAmt, total, total, 0.0, req.BaseDocID, req.Remarks, time.Now())
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	docID, _ := res.LastInsertId()
	for _, l := range req.Lines {
		_, err = tx.Exec(`INSERT INTO document_lines (document_id, line_num, product_id, description, quantity, unit_price, tax_rate, discount_pct, line_total)
			VALUES (?,?,?,?,?,?,?,?,?)`,
			docID, l.LineNum, l.ProductID, l.Description, l.Quantity, l.UnitPrice, l.TaxRate, l.DiscountPct, l.LineTotal)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
	}

	_, _ = tx.Exec(`UPDATE documents SET status='credited' WHERE id=?`, req.BaseDocID)
	_, _ = tx.Exec(database.SQL(`UPDATE customers SET balance = GREATEST(balance - ?, 0) WHERE id=?`), total, custID)

	if req.CashSessionID != nil {
		_, _ = tx.Exec(`INSERT INTO cash_movements (cash_session_id, movement_type, amount, description, reference_id, created_at)
			VALUES (?,'refund',?,?,?,?)`, *req.CashSessionID, total, "Devolución "+docNum+" / "+baseNum, docID, time.Now())
	}

	if err := tx.Commit(); err != nil {
		writeError(w, 500, err.Error())
		return
	}
	a.pushCreditNoteToB1(int(docID))
	doc, _ := a.loadDocument(int(docID))
	writeJSON(w, 201, doc)
}

func (a *API) ListDocuments(w http.ResponseWriter, r *http.Request) {
	docType := r.URL.Query().Get("type")
	q := `
		SELECT d.id, d.doc_type, d.doc_number, d.customer_id, c.card_code, c.card_name, IFNULL(c.tax_id,''),
		       d.store_id, s.name, d.warehouse_id, d.cash_session_id, d.user_id, u.full_name, d.status,
		       d.subtotal, d.tax_amount, d.discount_amount, d.total, d.paid_amount, d.balance,
		       d.base_doc_id, IFNULL(d.remarks,''), d.doc_date
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		JOIN stores s ON s.id = d.store_id
		JOIN users u ON u.id = d.user_id
		WHERE 1=1`
	args := []interface{}{}
	if docType != "" {
		q += ` AND d.doc_type = ?`
		args = append(args, docType)
	}
	q += ` ORDER BY d.doc_date DESC LIMIT 100`
	rows, err := a.DB.Query(q, args...)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	list := []models.Document{}
	for rows.Next() {
		d, err := scanDoc(rows)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		list = append(list, d)
	}
	writeJSON(w, 200, list)
}

func (a *API) GetDocument(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	doc, err := a.loadDocument(id)
	if err != nil {
		writeError(w, 404, "Documento no encontrado")
		return
	}
	writeJSON(w, 200, doc)
}

func (a *API) GetTicket(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	doc, err := a.loadDocument(id)
	if err != nil {
		writeError(w, 404, "Documento no encontrado")
		return
	}
	var store models.Store
	_ = a.DB.QueryRow(`SELECT id, code, name, IFNULL(address,''), IFNULL(phone,''), IFNULL(tax_id,'') FROM stores WHERE id=?`,
		doc.StoreID).Scan(&store.ID, &store.Code, &store.Name, &store.Address, &store.Phone, &store.TaxID)

	var payment *models.Payment
	var p models.Payment
	var docID sql.NullInt64
	var paySapEntry, paySapNum sql.NullInt64
	err = a.DB.QueryRow(`
		SELECT id, payment_number, customer_id, document_id, user_id, payment_method, amount, received_amount, change_amount, IFNULL(reference,''), payment_date,
		       sap_doc_entry, sap_doc_num
		FROM payments WHERE document_id=? ORDER BY id DESC LIMIT 1`, id).
		Scan(&p.ID, &p.PaymentNumber, &p.CustomerID, &docID, &p.UserID, &p.PaymentMethod, &p.Amount, &p.ReceivedAmount, &p.ChangeAmount, &p.Reference, &p.PaymentDate,
			&paySapEntry, &paySapNum)
	if err == nil {
		if docID.Valid {
			v := int(docID.Int64)
			p.DocumentID = &v
		}
		if paySapEntry.Valid {
			v := int(paySapEntry.Int64)
			p.SapDocEntry = &v
		}
		if paySapNum.Valid {
			v := int(paySapNum.Int64)
			p.SapDocNum = &v
		}
		payment = &p
	}

	writeJSON(w, 200, models.TicketData{
		Store: store, Document: *doc, Payment: payment, Cashier: doc.UserName, PrintedAt: time.Now(),
	})
}

func (a *API) loadDocument(id int) (*models.Document, error) {
	row := a.DB.QueryRow(`
		SELECT d.id, d.doc_type, d.doc_number, d.customer_id, c.card_code, c.card_name, IFNULL(c.tax_id,''),
		       d.store_id, s.name, d.warehouse_id, d.cash_session_id, d.user_id, u.full_name, d.status,
		       d.subtotal, d.tax_amount, d.discount_amount, d.total, d.paid_amount, d.balance,
		       d.base_doc_id, IFNULL(d.remarks,''), d.doc_date
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		JOIN stores s ON s.id = d.store_id
		JOIN users u ON u.id = d.user_id
		WHERE d.id = ?`, id)
	d, err := scanDoc(row)
	if err != nil {
		return nil, err
	}
	if d.BaseDocID != nil {
		_ = a.DB.QueryRow(`SELECT doc_number FROM documents WHERE id=?`, *d.BaseDocID).Scan(&d.BaseDocNumber)
	}
	var sapEntry, sapNum sql.NullInt64
	var sapStatus, sapErr sql.NullString
	_ = a.DB.QueryRow(`SELECT sap_doc_entry, sap_doc_num, sap_sync_status, sap_sync_error FROM documents WHERE id=?`, id).
		Scan(&sapEntry, &sapNum, &sapStatus, &sapErr)
	if sapEntry.Valid {
		v := int(sapEntry.Int64)
		d.SapDocEntry = &v
	}
	if sapNum.Valid {
		v := int(sapNum.Int64)
		d.SapDocNum = &v
	}
	if sapStatus.Valid {
		d.SapSyncStatus = sapStatus.String
	}
	if sapErr.Valid {
		d.SapSyncError = sapErr.String
	}
	rows, err := a.DB.Query(`
		SELECT dl.id, dl.line_num, dl.product_id, p.sku, dl.description, dl.quantity, dl.unit_price, dl.tax_rate, dl.discount_pct, dl.line_total
		FROM document_lines dl JOIN products p ON p.id = dl.product_id
		WHERE dl.document_id=? ORDER BY dl.line_num`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l models.DocumentLine
		_ = rows.Scan(&l.ID, &l.LineNum, &l.ProductID, &l.SKU, &l.Description, &l.Quantity, &l.UnitPrice, &l.TaxRate, &l.DiscountPct, &l.LineTotal)
		d.Lines = append(d.Lines, l)
	}
	return &d, nil
}

type scannable interface {
	Scan(dest ...interface{}) error
}

func scanDoc(row scannable) (models.Document, error) {
	var d models.Document
	var sessionID, baseDoc sql.NullInt64
	err := row.Scan(
		&d.ID, &d.DocType, &d.DocNumber, &d.CustomerID, &d.CustomerCode, &d.CustomerName, &d.CustomerTaxID,
		&d.StoreID, &d.StoreName, &d.WarehouseID, &sessionID, &d.UserID, &d.UserName, &d.Status,
		&d.Subtotal, &d.TaxAmount, &d.DiscountAmount, &d.Total, &d.PaidAmount, &d.Balance,
		&baseDoc, &d.Remarks, &d.DocDate,
	)
	if err != nil {
		return d, err
	}
	if sessionID.Valid {
		v := int(sessionID.Int64)
		d.CashSessionID = &v
	}
	if baseDoc.Valid {
		v := int(baseDoc.Int64)
		d.BaseDocID = &v
	}
	return d, nil
}

func intPtr(v int) *int { return &v }
