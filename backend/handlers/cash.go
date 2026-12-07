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

func (a *API) OpenCash(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	var req models.OpenCashRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	if req.RegisterID == 0 {
		writeError(w, 400, "Seleccione una caja")
		return
	}
	var openCount int
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM cash_sessions WHERE register_id = ? AND status = 'open'`, req.RegisterID).Scan(&openCount)
	if openCount > 0 {
		writeError(w, 409, "La caja ya tiene una sesión abierta")
		return
	}
	res, err := a.DB.Exec(
		`INSERT INTO cash_sessions (register_id, user_id, status, opening_amount, opened_at, notes) VALUES (?,?,'open',?,?,?)`,
		req.RegisterID, u.ID, req.OpeningAmount, time.Now(), req.Notes,
	)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	_, _ = a.DB.Exec(
		`INSERT INTO cash_movements (cash_session_id, movement_type, amount, description, created_at) VALUES (?,'in',?,'Apertura de caja',?)`,
		id, req.OpeningAmount, time.Now(),
	)
	a.getCashSession(w, int(id))
}

func (a *API) CloseCash(w http.ResponseWriter, r *http.Request) {
	var req models.CloseCashRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	var opening float64
	var status string
	err := a.DB.QueryRow(`SELECT opening_amount, status FROM cash_sessions WHERE id = ?`, req.SessionID).Scan(&opening, &status)
	if err != nil {
		writeError(w, 404, "Sesión no encontrada")
		return
	}
	if status != "open" {
		writeError(w, 409, "La sesión ya está cerrada")
		return
	}
	var movSum float64
	_ = a.DB.QueryRow(`
		SELECT IFNULL(SUM(CASE
			WHEN movement_type IN ('in','sale') THEN amount
			WHEN movement_type IN ('out','refund') THEN -amount
			ELSE 0 END), 0)
		FROM cash_movements WHERE cash_session_id = ?`, req.SessionID).Scan(&movSum)
	expected := round2(movSum)
	diff := round2(req.ClosingAmount - expected)
	now := time.Now()
	_, err = a.DB.Exec(database.SQL(`UPDATE cash_sessions SET status='closed', closing_amount=?, expected_amount=?, difference_amount=?, closed_at=?, notes=CONCAT(IFNULL(notes,''), ?) WHERE id=?`),
		req.ClosingAmount, expected, diff, now, "\n"+req.Notes, req.SessionID)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	a.getCashSession(w, req.SessionID)
}

func (a *API) CurrentCashSession(w http.ResponseWriter, r *http.Request) {
	registerID := r.URL.Query().Get("registerId")
	var id sql.NullInt64
	q := `SELECT id FROM cash_sessions WHERE status='open'`
	args := []interface{}{}
	if registerID != "" {
		q += ` AND register_id = ?`
		args = append(args, registerID)
	}
	q += ` ORDER BY opened_at DESC LIMIT 1`
	err := a.DB.QueryRow(q, args...).Scan(&id)
	if err != nil || !id.Valid {
		writeJSON(w, 200, nil)
		return
	}
	a.getCashSession(w, int(id.Int64))
}

func (a *API) ListCashSessions(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`
		SELECT cs.id, cs.register_id, cr.code, cr.name, cs.user_id, u.full_name, cs.status,
		       cs.opening_amount, cs.closing_amount, cs.expected_amount, cs.difference_amount,
		       cs.opened_at, cs.closed_at, IFNULL(cs.notes,'')
		FROM cash_sessions cs
		JOIN cash_registers cr ON cr.id = cs.register_id
		JOIN users u ON u.id = cs.user_id
		ORDER BY cs.opened_at DESC LIMIT 50`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var list []models.CashSession
	for rows.Next() {
		var s models.CashSession
		var closing, expected, diff sql.NullFloat64
		var closedAt sql.NullTime
		_ = rows.Scan(&s.ID, &s.RegisterID, &s.RegisterCode, &s.RegisterName, &s.UserID, &s.UserName, &s.Status,
			&s.OpeningAmount, &closing, &expected, &diff, &s.OpenedAt, &closedAt, &s.Notes)
		if closing.Valid {
			s.ClosingAmount = &closing.Float64
		}
		if expected.Valid {
			s.ExpectedAmount = &expected.Float64
		}
		if diff.Valid {
			s.DifferenceAmount = &diff.Float64
		}
		if closedAt.Valid {
			s.ClosedAt = &closedAt.Time
		}
		list = append(list, s)
	}
	if list == nil {
		list = []models.CashSession{}
	}
	writeJSON(w, 200, list)
}

func (a *API) getCashSession(w http.ResponseWriter, id int) {
	var s models.CashSession
	var closing, expected, diff sql.NullFloat64
	var closedAt sql.NullTime
	err := a.DB.QueryRow(`
		SELECT cs.id, cs.register_id, cr.code, cr.name, cs.user_id, u.full_name, cs.status,
		       cs.opening_amount, cs.closing_amount, cs.expected_amount, cs.difference_amount,
		       cs.opened_at, cs.closed_at, IFNULL(cs.notes,'')
		FROM cash_sessions cs
		JOIN cash_registers cr ON cr.id = cs.register_id
		JOIN users u ON u.id = cs.user_id
		WHERE cs.id = ?`, id).Scan(
		&s.ID, &s.RegisterID, &s.RegisterCode, &s.RegisterName, &s.UserID, &s.UserName, &s.Status,
		&s.OpeningAmount, &closing, &expected, &diff, &s.OpenedAt, &closedAt, &s.Notes)
	if err != nil {
		writeError(w, 404, "Sesión no encontrada")
		return
	}
	if closing.Valid {
		s.ClosingAmount = &closing.Float64
	}
	if expected.Valid {
		s.ExpectedAmount = &expected.Float64
	}
	if diff.Valid {
		s.DifferenceAmount = &diff.Float64
	}
	if closedAt.Valid {
		s.ClosedAt = &closedAt.Time
	}
	writeJSON(w, 200, s)
}
