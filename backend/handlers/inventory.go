package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"pos-sap/database"
	"pos-sap/middleware"
	"pos-sap/models"
	"pos-sap/sapb1"
)

func (a *API) ListInventory(w http.ResponseWriter, r *http.Request) {
	whID, _ := strconv.Atoi(r.URL.Query().Get("warehouseId"))
	if whID == 0 {
		whID = 1
	}
	rows, err := a.DB.Query(`
		SELECT p.id, p.sku, p.name, IFNULL(i.quantity,0), p.cost, p.unit_price
		FROM products p
		LEFT JOIN inventory i ON i.product_id = p.id AND i.warehouse_id = ?
		WHERE p.active = 1
		ORDER BY p.name`, whID)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	list := []models.InventoryItem{}
	for rows.Next() {
		var it models.InventoryItem
		_ = rows.Scan(&it.ProductID, &it.SKU, &it.Name, &it.Quantity, &it.UnitCost, &it.UnitPrice)
		list = append(list, it)
	}
	writeJSON(w, 200, list)
}

func (a *API) CreateInventoryOpening(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	var req models.InventoryOpeningRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	if req.WarehouseID == 0 || len(req.Lines) == 0 {
		writeError(w, 400, "Almacén y líneas obligatorios")
		return
	}

	tx, err := a.DB.Begin()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	docNum, err := database.NextDocNumber(tx, "inv_opening")
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}

	res, err := tx.Exec(`
		INSERT INTO inventory_openings (warehouse_id, user_id, doc_number, status, notes, created_at)
		VALUES (?,?,?,'posted',?,?)`, req.WarehouseID, u.ID, docNum, req.Notes, time.Now())
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	openID, _ := res.LastInsertId()

	for _, l := range req.Lines {
		if l.ProductID == 0 {
			continue
		}
		_, err = tx.Exec(`INSERT INTO inventory_opening_lines (opening_id, product_id, quantity, unit_cost) VALUES (?,?,?,?)`,
			openID, l.ProductID, l.Quantity, l.UnitCost)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if err = database.UpsertInventory(tx, req.WarehouseID, l.ProductID, l.Quantity, "set"); err != nil {
			writeError(w, 500, err.Error())
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, 500, err.Error())
		return
	}

	go func() {
		var b1lines []sapb1.DocLineIn
		for _, l := range req.Lines {
			var sku string
			_ = a.DB.QueryRow(`SELECT sku FROM products WHERE id=?`, l.ProductID).Scan(&sku)
			if sku == "" {
				continue
			}
			b1lines = append(b1lines, sapb1.DocLineIn{
				ItemCode: sku, Quantity: l.Quantity, UnitPrice: l.UnitCost,
			})
		}
		a.pushInventoryOpeningToB1(int(openID), b1lines)
	}()

	writeJSON(w, 201, map[string]interface{}{
		"id": openID, "docNumber": docNum, "warehouseId": req.WarehouseID, "status": "posted", "lines": req.Lines,
	})
}

func (a *API) ListInventoryOpenings(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`
		SELECT o.id, o.warehouse_id, w.name, o.user_id, u.full_name, o.doc_number, o.status, IFNULL(o.notes,''), o.created_at
		FROM inventory_openings o
		JOIN warehouses w ON w.id = o.warehouse_id
		JOIN users u ON u.id = o.user_id
		ORDER BY o.created_at DESC LIMIT 50`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	list := []models.InventoryOpening{}
	for rows.Next() {
		var o models.InventoryOpening
		_ = rows.Scan(&o.ID, &o.WarehouseID, &o.WarehouseName, &o.UserID, &o.UserName, &o.DocNumber, &o.Status, &o.Notes, &o.CreatedAt)
		list = append(list, o)
	}
	writeJSON(w, 200, list)
}

func (a *API) Dashboard(w http.ResponseWriter, r *http.Request) {
	var openSessions, todaySales, todayInvoices, lowStock int
	var todayAmount float64
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM cash_sessions WHERE status='open'`).Scan(&openSessions)
	_ = a.DB.QueryRow(database.SQL(`SELECT COUNT(*), IFNULL(SUM(total),0) FROM documents WHERE doc_type='invoice' AND DATE(doc_date)=CURDATE()`)).
		Scan(&todayInvoices, &todayAmount)
	_ = a.DB.QueryRow(database.SQL(`SELECT COUNT(*) FROM payments WHERE DATE(payment_date)=CURDATE()`)).Scan(&todaySales)
	_ = a.DB.QueryRow(`SELECT COUNT(*) FROM inventory WHERE quantity < 10`).Scan(&lowStock)
	writeJSON(w, 200, map[string]interface{}{
		"openSessions":  openSessions,
		"todayInvoices": todayInvoices,
		"todayAmount":   todayAmount,
		"todayPayments": todaySales,
		"lowStock":      lowStock,
	})
}
