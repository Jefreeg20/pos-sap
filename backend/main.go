package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"pos-sap/config"
	"pos-sap/database"
	"pos-sap/handlers"
	"pos-sap/middleware"
	"pos-sap/sapb1"
)

func main() {
	config.LoadDotEnv(
		filepath.Join("..", ".env"),
		".env",
	)
	cfg := config.Load()
	db := database.Connect(cfg.DSN(), cfg.DBName)
	defer db.Close()
	database.EnsureB1Schema(db)
	database.ApplyB1EnvSettings(db, cfg.B1Enabled, cfg.B1URL, cfg.B1Company, cfg.B1User, cfg.B1Pass, cfg.B1Whs, cfg.B1Cash, cfg.B1Card, cfg.B1Transfer, cfg.B1Tax, cfg.B1Insecure, cfg.B1Lang)

	b1Settings := sapb1.Settings{
		Enabled: cfg.B1Enabled, BaseURL: cfg.B1URL, CompanyDB: cfg.B1Company,
		UserName: cfg.B1User, Password: cfg.B1Pass, Warehouse: cfg.B1Whs,
		CashAccount: cfg.B1Cash, CardAccount: cfg.B1Card, TransferAcct: cfg.B1Transfer,
		TaxCode: cfg.B1Tax, InsecureTLS: cfg.B1Insecure, Language: cfg.B1Lang,
	}
	b1 := sapb1.NewClient(b1Settings)
	api := &handlers.API{DB: db, Secret: cfg.JWTSecret, B1: b1}
	api.ReloadB1FromDB()

	// Catálogo POS = artículos/clientes SAP (ocultar demo local) + keep-alive SL
	if cfg.B1Enabled {
		_, _ = db.Exec(`UPDATE products SET active=0 WHERE sku LIKE 'P-%'`)
		_, _ = db.Exec(`UPDATE products SET active=0 WHERE sku IN ('A00006')`)
		_, _ = db.Exec(`UPDATE customers SET active=0 WHERE card_code IN ('C0001','C0002','C0003','C0004')`)
		b1.StartKeepAlive(45 * time.Second)
		go func() {
			if n, err := b1.SyncItems(db); err != nil {
				log.Println("sync items startup:", err)
			} else {
				log.Printf("sync items startup: %d\n", n)
			}
			if n, err := b1.SyncCustomers(db); err != nil {
				log.Println("sync customers startup:", err)
			} else {
				log.Printf("sync customers startup: %d\n", n)
			}
		}()
	}

	auth := middleware.Auth(cfg.JWTSecret)

	r := mux.NewRouter()
	apiR := r.PathPrefix("/api").Subrouter()

	apiR.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","app":"POS SAP B1","integration":"Service Layer"}`))
	}).Methods("GET")

	apiR.HandleFunc("/auth/login", api.Login).Methods("POST")

	prot := apiR.PathPrefix("").Subrouter()
	prot.Use(auth)
	prot.HandleFunc("/auth/me", api.Me).Methods("GET")
	prot.HandleFunc("/dashboard", api.Dashboard).Methods("GET")

	prot.HandleFunc("/products", api.ListProducts).Methods("GET")
	prot.HandleFunc("/customers", api.ListCustomers).Methods("GET")
	prot.HandleFunc("/stores", api.ListStores).Methods("GET")
	prot.HandleFunc("/registers", api.ListRegisters).Methods("GET")
	prot.HandleFunc("/warehouses", api.ListWarehouses).Methods("GET")

	prot.HandleFunc("/cash/open", api.OpenCash).Methods("POST")
	prot.HandleFunc("/cash/close", api.CloseCash).Methods("POST")
	prot.HandleFunc("/cash/current", api.CurrentCashSession).Methods("GET")
	prot.HandleFunc("/cash/sessions", api.ListCashSessions).Methods("GET")

	prot.HandleFunc("/invoices", api.CreateInvoice).Methods("POST")
	prot.HandleFunc("/documents", api.ListDocuments).Methods("GET")
	prot.HandleFunc("/documents/{id}", api.GetDocument).Methods("GET")
	prot.HandleFunc("/documents/{id}/ticket", api.GetTicket).Methods("GET")
	prot.HandleFunc("/documents/{id}/resync", api.ResyncDocument).Methods("POST")
	prot.HandleFunc("/credit-notes", api.CreateCreditNote).Methods("POST")

	prot.HandleFunc("/payments", api.CreatePayment).Methods("POST")
	prot.HandleFunc("/payments", api.ListPayments).Methods("GET")

	prot.HandleFunc("/inventory", api.ListInventory).Methods("GET")
	prot.HandleFunc("/inventory/openings", api.CreateInventoryOpening).Methods("POST")
	prot.HandleFunc("/inventory/openings", api.ListInventoryOpenings).Methods("GET")

	// SAP B1 Service Layer
	prot.HandleFunc("/b1/settings", api.GetB1Settings).Methods("GET")
	prot.HandleFunc("/b1/settings", api.SaveB1Settings).Methods("POST")
	prot.HandleFunc("/b1/test", api.TestB1).Methods("POST")
	prot.HandleFunc("/b1/live", api.LiveB1).Methods("GET")
	prot.HandleFunc("/b1/sync", api.SyncB1).Methods("POST")
	prot.HandleFunc("/b1/logs", api.ListB1Logs).Methods("GET")
	prot.HandleFunc("/b1/sales-docs", api.ListB1SalesDocs).Methods("GET")
	prot.HandleFunc("/b1/sales-docs/{type}/{entry}", api.GetB1SalesDoc).Methods("GET")

	webRoot := findWebRoot()
	fs := http.FileServer(http.Dir(webRoot))
	r.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// Evitar caché agresiva del navegador/UI5 en JS/XML/CSS (cambios de formato no “salen”)
		ext := strings.ToLower(filepath.Ext(req.URL.Path))
		switch ext {
		case ".js", ".xml", ".css", ".html", ".json", ".properties":
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}
		path := filepath.Join(webRoot, req.URL.Path)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, req)
			return
		}
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		http.ServeFile(w, req, filepath.Join(webRoot, "index.html"))
	}))

	handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	}).Handler(r)

	addr := ":" + cfg.Port
	fmt.Println("========================================")
	fmt.Println("  POS SAP Business One — Web Client")
	fmt.Println("  Service Layer · Fiori · Go · MySQL")
	fmt.Println("  POS → http://localhost" + addr)
	fmt.Println("  (BELCAM IA suele usar :8080; este POS usa :8090)")
	fmt.Println("========================================")
	log.Fatal(http.ListenAndServe(addr, handler))
}

func findWebRoot() string {
	candidates := []string{
		filepath.Join("..", "frontend", "webapp"),
		filepath.Join("frontend", "webapp"),
		"webapp",
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "index.html")); err == nil {
			abs, _ := filepath.Abs(c)
			fmt.Println("✓ Frontend:", abs)
			return abs
		}
	}
	log.Println("⚠ No se encontró frontend/webapp; solo API disponible")
	_ = os.MkdirAll("webapp", 0755)
	return "webapp"
}
