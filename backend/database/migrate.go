package database

import (
	"database/sql"
	"log"
)

func EnsureB1Schema(db *sql.DB) {
	// Chile/SBOWI: TaxCode IVA si quedó vacío o IGV de syncs previos
	_, _ = db.Exec(`UPDATE b1_settings SET tax_code='IVA' WHERE id=1 AND (tax_code IS NULL OR tax_code='' OR tax_code='IGV')`)
	ensureCol := func(table, col, def string) {
		if Dialect == "sqlite" {
			var n int
			_ = db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('` + table + `') WHERE name=?`, col).Scan(&n)
			if n == 0 {
				if _, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + col + ` ` + def); err != nil {
					log.Println("migrate col:", table+"."+col, err)
				}
			}
			return
		}
		var n int
		_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME=? AND COLUMN_NAME=?`, table, col).Scan(&n)
		if n == 0 {
			if _, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + col + ` ` + def); err != nil {
				log.Println("migrate col:", table+"."+col, err)
			}
		}
	}
	ensureCol("documents", "sap_base_type", "INTEGER")
	ensureCol("documents", "sap_base_entry", "INTEGER")
	ensureCol("documents", "sap_base_num", "INTEGER")
	ensureCol("document_lines", "sap_base_line", "INTEGER")
	if Dialect == "sqlite" {
		return
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS b1_settings (
			id INT PRIMARY KEY DEFAULT 1,
			enabled TINYINT(1) DEFAULT 0,
			base_url VARCHAR(255) DEFAULT '',
			company_db VARCHAR(80) DEFAULT '',
			user_name VARCHAR(80) DEFAULT '',
			password VARCHAR(120) DEFAULT '',
			warehouse VARCHAR(20) DEFAULT '01',
			cash_account VARCHAR(40) DEFAULT '',
			card_account VARCHAR(40) DEFAULT '',
			transfer_account VARCHAR(40) DEFAULT '',
			tax_code VARCHAR(20) DEFAULT 'IVA',
			insecure_tls TINYINT(1) DEFAULT 1,
			language INT DEFAULT 25,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS b1_sync_log (
			id INT AUTO_INCREMENT PRIMARY KEY,
			action VARCHAR(60) NOT NULL,
			message TEXT,
			ok TINYINT(1) DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`INSERT IGNORE INTO b1_settings (id, enabled) VALUES (1, 0)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			log.Println("migrate:", err)
		}
	}
	addCol := func(table, col, def string) {
		var n int
		_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME=? AND COLUMN_NAME=?`, table, col).Scan(&n)
		if n == 0 {
			if _, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + col + ` ` + def); err != nil {
				log.Println("migrate col:", table+"."+col, err)
			}
		}
	}
	addCol("documents", "sap_doc_entry", "INT NULL")
	addCol("documents", "sap_doc_num", "INT NULL")
	addCol("documents", "sap_sync_status", "VARCHAR(20) DEFAULT 'pending'")
	addCol("documents", "sap_sync_error", "TEXT NULL")
	addCol("payments", "sap_doc_entry", "INT NULL")
	addCol("payments", "sap_doc_num", "INT NULL")
	addCol("payments", "sap_sync_status", "VARCHAR(20) DEFAULT 'pending'")
	addCol("payments", "sap_sync_error", "TEXT NULL")
	addCol("inventory_openings", "sap_doc_entry", "INT NULL")
	addCol("inventory_openings", "sap_sync_status", "VARCHAR(20) DEFAULT 'pending'")
	addCol("inventory_openings", "sap_sync_error", "TEXT NULL")
	addCol("warehouses", "sap_whs_code", "VARCHAR(20) NULL")
}
