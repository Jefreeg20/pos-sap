package database

import "database/sql"

func UpsertInventory(exec interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}, warehouseID, productID int, quantity float64, mode string) error {
	// mode: "set" | "add"
	if Dialect == "sqlite" {
		if mode == "add" {
			_, err := exec.Exec(`
				INSERT INTO inventory (warehouse_id, product_id, quantity) VALUES (?,?,?)
				ON CONFLICT(warehouse_id, product_id) DO UPDATE SET quantity = quantity + excluded.quantity`,
				warehouseID, productID, quantity)
			return err
		}
		_, err := exec.Exec(`
			INSERT INTO inventory (warehouse_id, product_id, quantity) VALUES (?,?,?)
			ON CONFLICT(warehouse_id, product_id) DO UPDATE SET quantity = excluded.quantity`,
			warehouseID, productID, quantity)
		return err
	}
	if mode == "add" {
		_, err := exec.Exec(`INSERT INTO inventory (warehouse_id, product_id, quantity) VALUES (?,?,?)
			ON DUPLICATE KEY UPDATE quantity = quantity + ?`, warehouseID, productID, quantity, quantity)
		return err
	}
	_, err := exec.Exec(`INSERT INTO inventory (warehouse_id, product_id, quantity) VALUES (?,?,?)
		ON DUPLICATE KEY UPDATE quantity = ?`, warehouseID, productID, quantity, quantity)
	return err
}

func UpsertProduct(exec interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}, sku string, barcode interface{}, name string, price, taxRate float64) error {
	if Dialect == "sqlite" {
		_, err := exec.Exec(`
			INSERT INTO products (sku, barcode, name, unit_price, tax_rate, active)
			VALUES (?,?,?,?,?,1)
			ON CONFLICT(sku) DO UPDATE SET barcode=excluded.barcode, name=excluded.name,
				unit_price=excluded.unit_price, tax_rate=excluded.tax_rate, active=1`,
			sku, barcode, name, price, taxRate)
		return err
	}
	_, err := exec.Exec(`
		INSERT INTO products (sku, barcode, name, unit_price, tax_rate, active)
		VALUES (?,?,?,?,?,1)
		ON DUPLICATE KEY UPDATE barcode=VALUES(barcode), name=VALUES(name),
			unit_price=VALUES(unit_price), tax_rate=VALUES(tax_rate), active=1`,
		sku, barcode, name, price, taxRate)
	return err
}

func UpsertCustomer(exec interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}, cardCode, cardName, taxID, email, phone, address string, creditLimit, balance float64) error {
	if Dialect == "sqlite" {
		_, err := exec.Exec(`
			INSERT INTO customers (card_code, card_name, tax_id, email, phone, address, credit_limit, balance, active)
			VALUES (?,?,?,?,?,?,?,?,1)
			ON CONFLICT(card_code) DO UPDATE SET
				card_name=excluded.card_name, tax_id=excluded.tax_id, email=excluded.email,
				phone=excluded.phone, address=excluded.address, credit_limit=excluded.credit_limit,
				balance=excluded.balance, active=1`,
			cardCode, cardName, taxID, email, phone, address, creditLimit, balance)
		return err
	}
	_, err := exec.Exec(`
		INSERT INTO customers (card_code, card_name, tax_id, email, phone, address, credit_limit, balance, active)
		VALUES (?,?,?,?,?,?,?,?,1)
		ON DUPLICATE KEY UPDATE card_name=VALUES(card_name), tax_id=VALUES(tax_id), email=VALUES(email),
			phone=VALUES(phone), address=VALUES(address), credit_limit=VALUES(credit_limit), balance=VALUES(balance), active=1`,
		cardCode, cardName, taxID, email, phone, address, creditLimit, balance)
	return err
}

func UpsertB1Settings(exec interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}, args ...interface{}) error {
	if Dialect == "sqlite" {
		_, err := exec.Exec(`
			INSERT INTO b1_settings (id, enabled, base_url, company_db, user_name, password, warehouse,
				cash_account, card_account, transfer_account, tax_code, insecure_tls, language)
			VALUES (1,?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET
				enabled=excluded.enabled, base_url=excluded.base_url, company_db=excluded.company_db,
				user_name=excluded.user_name, password=excluded.password, warehouse=excluded.warehouse,
				cash_account=excluded.cash_account, card_account=excluded.card_account,
				transfer_account=excluded.transfer_account, tax_code=excluded.tax_code,
				insecure_tls=excluded.insecure_tls, language=excluded.language`, args...)
		return err
	}
	_, err := exec.Exec(`
		INSERT INTO b1_settings (id, enabled, base_url, company_db, user_name, password, warehouse,
			cash_account, card_account, transfer_account, tax_code, insecure_tls, language)
		VALUES (1,?,?,?,?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE enabled=VALUES(enabled), base_url=VALUES(base_url), company_db=VALUES(company_db),
			user_name=VALUES(user_name), password=VALUES(password), warehouse=VALUES(warehouse),
			cash_account=VALUES(cash_account), card_account=VALUES(card_account),
			transfer_account=VALUES(transfer_account), tax_code=VALUES(tax_code),
			insecure_tls=VALUES(insecure_tls), language=VALUES(language)`, args...)
	return err
}
