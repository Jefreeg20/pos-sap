package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"pos-sap/database"
	"pos-sap/middleware"
	"pos-sap/models"
)

func (a *API) CreatePayment(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	var req models.CreatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	if req.CustomerID == 0 || req.Amount <= 0 {
		writeError(w, 400, "Cliente y monto son obligatorios")
		return
	}
	if req.ReceivedAmount <= 0 {
		req.ReceivedAmount = req.Amount
	}
	change := round2(req.ReceivedAmount - req.Amount)
	if change < 0 {
		writeError(w, 400, "Monto recibido insuficiente")
		return
	}
	method := req.PaymentMethod
	if method == "" {
		method = "cash"
	}

	tx, err := a.DB.Begin()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	payNum, err := database.NextDocNumber(tx, "payment")
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}

	var sessionID, docID interface{}
	if req.CashSessionID != nil {
		sessionID = *req.CashSessionID
	}
	if req.DocumentID != nil {
		docID = *req.DocumentID
		var balance float64
		var status string
		err = tx.QueryRow(database.SQL(`SELECT balance, status FROM documents WHERE id=? AND doc_type='invoice' FOR UPDATE`), *req.DocumentID).
			Scan(&balance, &status)
		if err != nil {
			writeError(w, 404, "Factura no encontrada")
			return
		}
		if status == "cancelled" || status == "credited" {
			writeError(w, 409, "Documento no admite pago")
			return
		}
		if req.Amount > balance+0.001 {
			writeError(w, 400, "El pago excede el saldo de la factura")
			return
		}
		newPaid := round2(balance - req.Amount)
		newStatus := "open"
		if newPaid <= 0.01 {
			newStatus = "paid"
			newPaid = 0
		}
		_, err = tx.Exec(`UPDATE documents SET paid_amount = paid_amount + ?, balance = ?, status = ? WHERE id=?`,
			req.Amount, newPaid, newStatus, *req.DocumentID)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
	}

	res, err := tx.Exec(`
		INSERT INTO payments (payment_number, customer_id, document_id, cash_session_id, user_id,
			payment_method, amount, received_amount, change_amount, reference, payment_date)
		VALUES (?,?,?,?,?, ?,?,?,?,?,?)`,
		payNum, req.CustomerID, docID, sessionID, u.ID,
		method, req.Amount, req.ReceivedAmount, change, req.Reference, time.Now())
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	payID, _ := res.LastInsertId()
	_, _ = tx.Exec(database.SQL(`UPDATE customers SET balance = GREATEST(balance - ?, 0) WHERE id=?`), req.Amount, req.CustomerID)

	if req.CashSessionID != nil {
		cashAmt := 0.0
		switch method {
		case "cash":
			cashAmt = req.Amount
		case "mixed":
			if c, _, ok := parseMixedRef(req.Reference); ok {
				cashAmt = c
			}
		}
		if cashAmt > 0 {
			_, _ = tx.Exec(`INSERT INTO cash_movements (cash_session_id, movement_type, amount, description, reference_id, created_at)
				VALUES (?,'sale',?,?,?,?)`, *req.CashSessionID, cashAmt, "Pago recibido "+payNum, payID, time.Now())
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, 500, err.Error())
		return
	}

	go a.pushPaymentToB1(int(payID))

	p := models.Payment{
		ID: int(payID), PaymentNumber: payNum, CustomerID: req.CustomerID, DocumentID: req.DocumentID,
		CashSessionID: req.CashSessionID, UserID: u.ID, UserName: u.FullName,
		PaymentMethod: method, Amount: req.Amount, ReceivedAmount: req.ReceivedAmount,
		ChangeAmount: change, Reference: req.Reference, PaymentDate: time.Now(),
	}
	writeJSON(w, 201, p)
}

func (a *API) ListPayments(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`
		SELECT p.id, p.payment_number, p.customer_id, c.card_name, p.document_id, IFNULL(d.doc_number,''),
		       p.cash_session_id, p.user_id, u.full_name, p.payment_method, p.amount, p.received_amount,
		       p.change_amount, IFNULL(p.reference,''), p.payment_date
		FROM payments p
		JOIN customers c ON c.id = p.customer_id
		JOIN users u ON u.id = p.user_id
		LEFT JOIN documents d ON d.id = p.document_id
		ORDER BY p.payment_date DESC LIMIT 100`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	list := []models.Payment{}
	for rows.Next() {
		var p models.Payment
		var docID, sessID sql.NullInt64
		_ = rows.Scan(&p.ID, &p.PaymentNumber, &p.CustomerID, &p.CustomerName, &docID, &p.DocNumber,
			&sessID, &p.UserID, &p.UserName, &p.PaymentMethod, &p.Amount, &p.ReceivedAmount,
			&p.ChangeAmount, &p.Reference, &p.PaymentDate)
		if docID.Valid {
			v := int(docID.Int64)
			p.DocumentID = &v
		}
		if sessID.Valid {
			v := int(sessID.Int64)
			p.CashSessionID = &v
		}
		list = append(list, p)
	}
	writeJSON(w, 200, list)
}
