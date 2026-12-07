package handlers

import (
	"net/http"
	"strconv"

	"pos-sap/models"
)

func (a *API) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	whID, _ := strconv.Atoi(r.URL.Query().Get("warehouseId"))
	if whID == 0 {
		whID = 1
	}
	sqlStr := `
		SELECT p.id, p.sku, IFNULL(p.barcode,''), p.name, IFNULL(p.category_id,0),
		       IFNULL(c.name,''), p.unit_price, p.tax_rate, IFNULL(i.quantity,0)
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN inventory i ON i.product_id = p.id AND i.warehouse_id = ?
		WHERE p.active = 1`
	args := []interface{}{whID}
	if q != "" {
		sqlStr += ` AND (p.name LIKE ? OR p.sku LIKE ? OR p.barcode LIKE ?)`
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	sqlStr += ` ORDER BY p.name LIMIT 200`
	rows, err := a.DB.Query(sqlStr, args...)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var list []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.CategoryID, &p.Category, &p.UnitPrice, &p.TaxRate, &p.Stock); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		list = append(list, p)
	}
	if list == nil {
		list = []models.Product{}
	}
	writeJSON(w, 200, list)
}

func (a *API) ListCustomers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	sqlStr := `SELECT id, card_code, card_name, IFNULL(tax_id,''), IFNULL(email,''), IFNULL(phone,''), IFNULL(address,''), credit_limit, balance
		FROM customers WHERE active = 1`
	args := []interface{}{}
	if q != "" {
		sqlStr += ` AND (card_name LIKE ? OR card_code LIKE ? OR tax_id LIKE ?)`
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	sqlStr += ` ORDER BY card_name LIMIT 100`
	rows, err := a.DB.Query(sqlStr, args...)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var list []models.Customer
	for rows.Next() {
		var c models.Customer
		if err := rows.Scan(&c.ID, &c.CardCode, &c.CardName, &c.TaxID, &c.Email, &c.Phone, &c.Address, &c.CreditLimit, &c.Balance); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		list = append(list, c)
	}
	if list == nil {
		list = []models.Customer{}
	}
	writeJSON(w, 200, list)
}

func (a *API) ListStores(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`SELECT id, code, name, IFNULL(address,''), IFNULL(phone,''), IFNULL(tax_id,'') FROM stores WHERE active = 1`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var list []models.Store
	for rows.Next() {
		var s models.Store
		_ = rows.Scan(&s.ID, &s.Code, &s.Name, &s.Address, &s.Phone, &s.TaxID)
		list = append(list, s)
	}
	writeJSON(w, 200, list)
}

func (a *API) ListRegisters(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`SELECT id, store_id, code, name FROM cash_registers WHERE active = 1`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var list []models.CashRegister
	for rows.Next() {
		var c models.CashRegister
		_ = rows.Scan(&c.ID, &c.StoreID, &c.Code, &c.Name)
		list = append(list, c)
	}
	writeJSON(w, 200, list)
}

func (a *API) ListWarehouses(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`SELECT id, store_id, code, name FROM warehouses`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var list []models.Warehouse
	for rows.Next() {
		var wh models.Warehouse
		_ = rows.Scan(&wh.ID, &wh.StoreID, &wh.Code, &wh.Name)
		list = append(list, wh)
	}
	writeJSON(w, 200, list)
}
