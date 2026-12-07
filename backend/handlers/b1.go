package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"pos-sap/database"
	"pos-sap/sapb1"
)

func (a *API) ReloadB1FromDB() sapb1.Settings {
	s := a.loadB1SettingsFromDB()
	a.B1.UpdateSettings(s)
	return s
}

func (a *API) loadB1SettingsFromDB() sapb1.Settings {
	s := a.B1.GetSettings()
	var enabled, insecure int
	var pass string
	err := a.DB.QueryRow(`
		SELECT enabled, IFNULL(base_url,''), IFNULL(company_db,''), IFNULL(user_name,''), IFNULL(password,''),
		       IFNULL(warehouse,'01'), IFNULL(cash_account,''), IFNULL(card_account,''), IFNULL(transfer_account,''),
		       IFNULL(tax_code,''), insecure_tls, language
		FROM b1_settings WHERE id=1`).Scan(
		&enabled, &s.BaseURL, &s.CompanyDB, &s.UserName, &pass,
		&s.Warehouse, &s.CashAccount, &s.CardAccount, &s.TransferAcct,
		&s.TaxCode, &insecure, &s.Language)
	if err == nil {
		s.Enabled = enabled == 1
		s.InsecureTLS = insecure == 1
		if pass != "" {
			s.Password = pass
		}
	}
	return s
}

func (a *API) GetB1Settings(w http.ResponseWriter, r *http.Request) {
	s := a.loadB1SettingsFromDB()
	a.B1.UpdateSettings(s)
	out := a.B1.GetSettings()
	st := a.B1.Status()
	writeJSON(w, 200, map[string]interface{}{
		"settings": out,
		"status":   st,
	})
}

func (a *API) SaveB1Settings(w http.ResponseWriter, r *http.Request) {
	var req sapb1.Settings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "JSON inválido")
		return
	}
	cur := a.loadB1SettingsFromDB()
	if req.Password == "" {
		req.Password = cur.Password
	}
	en, insec := 0, 0
	if req.Enabled {
		en = 1
	}
	if req.InsecureTLS {
		insec = 1
	}
	err := database.UpsertB1Settings(a.DB,
		en, req.BaseURL, req.CompanyDB, req.UserName, req.Password, req.Warehouse,
		req.CashAccount, req.CardAccount, req.TransferAcct, req.TaxCode, insec, req.Language)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	a.B1.UpdateSettings(req)
	a.logB1("settings", "Configuración Service Layer guardada", true)
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (a *API) TestB1(w http.ResponseWriter, r *http.Request) {
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	msg, err := a.B1.TestConnection()
	if err != nil {
		a.logB1("test", err.Error(), false)
		writeError(w, 400, err.Error())
		return
	}
	a.logB1("test", msg, true)
	writeJSON(w, 200, map[string]string{"message": msg})
}

// LiveB1: ping en vivo al Service Layer (sesión + latencia).
func (a *API) LiveB1(w http.ResponseWriter, r *http.Request) {
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	st := a.B1.Status()
	enabled, _ := st["enabled"].(bool)
	if !enabled {
		writeJSON(w, 200, map[string]interface{}{
			"enabled": false, "connected": false, "message": "Integración B1 deshabilitada",
		})
		return
	}
	err := a.B1.Ping()
	st = a.B1.Status()
	out := map[string]interface{}{
		"enabled":   true,
		"connected": err == nil,
		"companyDB": st["companyDB"],
		"loggedIn":  st["loggedIn"],
		"latencyMs": st["latencyMs"],
		"lastPing":  st["lastPing"],
		"lastSync":  st["lastSync"],
		"message":   "SAP B1 en línea",
	}
	if err != nil {
		out["message"] = err.Error()
		out["lastError"] = err.Error()
	}
	writeJSON(w, 200, out)
}

func (a *API) SyncB1(w http.ResponseWriter, r *http.Request) {
	a.B1.UpdateSettings(a.loadB1SettingsFromDB())
	if !a.B1.Enabled() {
		writeError(w, 400, "Active la integración SAP B1 primero")
		return
	}
	var req struct {
		Scope string `json:"scope"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Scope == "" {
		req.Scope = "all"
	}
	result := map[string]interface{}{}
	if req.Scope == "all" || req.Scope == "items" {
		n, err := a.B1.SyncItems(a.DB)
		if err != nil {
			a.logB1("sync_items", err.Error(), false)
			writeError(w, 500, "Items: "+err.Error())
			return
		}
		result["items"] = n
		a.logB1("sync_items", "Sincronizados "+strconv.Itoa(n)+" productos", true)
	}
	if req.Scope == "all" || req.Scope == "customers" {
		n, err := a.B1.SyncCustomers(a.DB)
		if err != nil {
			a.logB1("sync_customers", err.Error(), false)
			writeError(w, 500, "Clientes: "+err.Error())
			return
		}
		result["customers"] = n
		a.logB1("sync_customers", "Sincronizados "+strconv.Itoa(n)+" clientes", true)
	}
	writeJSON(w, 200, result)
}

func (a *API) ListB1Logs(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(`SELECT id, action, IFNULL(message,''), ok, created_at FROM b1_sync_log ORDER BY id DESC LIMIT 50`)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()
	list := []map[string]interface{}{}
	for rows.Next() {
		var id, okFlag int
		var action, msg string
		var at time.Time
		_ = rows.Scan(&id, &action, &msg, &okFlag, &at)
		list = append(list, map[string]interface{}{
			"id": id, "action": action, "message": msg, "ok": okFlag == 1, "createdAt": at,
		})
	}
	writeJSON(w, 200, list)
}

func (a *API) logB1(action, msg string, ok bool) {
	v := 0
	if ok {
		v = 1
	}
	_, _ = a.DB.Exec(`INSERT INTO b1_sync_log (action, message, ok) VALUES (?,?,?)`, action, msg, v)
}
