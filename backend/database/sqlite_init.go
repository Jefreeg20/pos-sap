package database

import (
	"database/sql"
	"log"
)

func InitSQLite(db *sql.DB) {
	schema := `
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  full_name TEXT NOT NULL,
  role TEXT DEFAULT 'cashier',
  active INTEGER DEFAULT 1,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS stores (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  address TEXT, phone TEXT, tax_id TEXT,
  active INTEGER DEFAULT 1
);
CREATE TABLE IF NOT EXISTS cash_registers (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  store_id INTEGER NOT NULL,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  active INTEGER DEFAULT 1,
  UNIQUE(store_id, code)
);
CREATE TABLE IF NOT EXISTS cash_sessions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  register_id INTEGER NOT NULL,
  user_id INTEGER NOT NULL,
  status TEXT DEFAULT 'open',
  opening_amount REAL NOT NULL DEFAULT 0,
  closing_amount REAL, expected_amount REAL, difference_amount REAL,
  opened_at DATETIME NOT NULL,
  closed_at DATETIME,
  notes TEXT
);
CREATE TABLE IF NOT EXISTS categories (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS products (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  sku TEXT NOT NULL UNIQUE,
  barcode TEXT,
  name TEXT NOT NULL,
  category_id INTEGER,
  unit_price REAL NOT NULL DEFAULT 0,
  tax_rate REAL NOT NULL DEFAULT 19,
  cost REAL DEFAULT 0,
  active INTEGER DEFAULT 1
);
CREATE TABLE IF NOT EXISTS warehouses (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  store_id INTEGER NOT NULL,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  sap_whs_code TEXT,
  UNIQUE(store_id, code)
);
CREATE TABLE IF NOT EXISTS inventory (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  warehouse_id INTEGER NOT NULL,
  product_id INTEGER NOT NULL,
  quantity REAL NOT NULL DEFAULT 0,
  UNIQUE(warehouse_id, product_id)
);
CREATE TABLE IF NOT EXISTS inventory_openings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  warehouse_id INTEGER NOT NULL,
  user_id INTEGER NOT NULL,
  doc_number TEXT NOT NULL UNIQUE,
  status TEXT DEFAULT 'posted',
  notes TEXT,
  sap_doc_entry INTEGER,
  sap_sync_status TEXT DEFAULT 'pending',
  sap_sync_error TEXT,
  created_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS inventory_opening_lines (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  opening_id INTEGER NOT NULL,
  product_id INTEGER NOT NULL,
  quantity REAL NOT NULL,
  unit_cost REAL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS customers (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  card_code TEXT NOT NULL UNIQUE,
  card_name TEXT NOT NULL,
  tax_id TEXT, email TEXT, phone TEXT, address TEXT,
  credit_limit REAL DEFAULT 0,
  balance REAL DEFAULT 0,
  active INTEGER DEFAULT 1
);
CREATE TABLE IF NOT EXISTS documents (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_type TEXT NOT NULL,
  doc_number TEXT NOT NULL UNIQUE,
  customer_id INTEGER NOT NULL,
  store_id INTEGER NOT NULL,
  warehouse_id INTEGER NOT NULL,
  cash_session_id INTEGER,
  user_id INTEGER NOT NULL,
  status TEXT DEFAULT 'open',
  subtotal REAL NOT NULL DEFAULT 0,
  tax_amount REAL NOT NULL DEFAULT 0,
  discount_amount REAL NOT NULL DEFAULT 0,
  total REAL NOT NULL DEFAULT 0,
  paid_amount REAL NOT NULL DEFAULT 0,
  balance REAL NOT NULL DEFAULT 0,
  base_doc_id INTEGER,
  remarks TEXT,
  doc_date DATETIME NOT NULL,
  sap_doc_entry INTEGER,
  sap_doc_num INTEGER,
  sap_sync_status TEXT DEFAULT 'pending',
  sap_sync_error TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS document_lines (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  document_id INTEGER NOT NULL,
  line_num INTEGER NOT NULL,
  product_id INTEGER NOT NULL,
  description TEXT NOT NULL,
  quantity REAL NOT NULL,
  unit_price REAL NOT NULL,
  tax_rate REAL NOT NULL DEFAULT 19,
  discount_pct REAL DEFAULT 0,
  line_total REAL NOT NULL
);
CREATE TABLE IF NOT EXISTS payments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  payment_number TEXT NOT NULL UNIQUE,
  customer_id INTEGER NOT NULL,
  document_id INTEGER,
  cash_session_id INTEGER,
  user_id INTEGER NOT NULL,
  payment_method TEXT NOT NULL DEFAULT 'cash',
  amount REAL NOT NULL,
  received_amount REAL NOT NULL,
  change_amount REAL NOT NULL DEFAULT 0,
  reference TEXT,
  payment_date DATETIME NOT NULL,
  sap_doc_entry INTEGER,
  sap_doc_num INTEGER,
  sap_sync_status TEXT DEFAULT 'pending',
  sap_sync_error TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS cash_movements (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  cash_session_id INTEGER NOT NULL,
  movement_type TEXT NOT NULL,
  amount REAL NOT NULL,
  description TEXT,
  reference_id INTEGER,
  created_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS doc_sequences (
  doc_type TEXT PRIMARY KEY,
  prefix TEXT NOT NULL,
  next_number INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS b1_settings (
  id INTEGER PRIMARY KEY DEFAULT 1,
  enabled INTEGER DEFAULT 0,
  base_url TEXT DEFAULT '',
  company_db TEXT DEFAULT '',
  user_name TEXT DEFAULT '',
  password TEXT DEFAULT '',
  warehouse TEXT DEFAULT '01',
  cash_account TEXT DEFAULT '',
  card_account TEXT DEFAULT '',
  transfer_account TEXT DEFAULT '',
  tax_code TEXT DEFAULT 'IVA',
  insecure_tls INTEGER DEFAULT 1,
  language INTEGER DEFAULT 25,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS b1_sync_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  action TEXT NOT NULL,
  message TEXT,
  ok INTEGER DEFAULT 1,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("schema sqlite: %v", err)
	}

	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n > 0 {
		return
	}
	log.Println("✓ Cargando datos demo en SQLite...")
	seed := `
INSERT INTO users (username, password_hash, full_name, role) VALUES
('admin', 'x', 'Administrador POS', 'admin'),
('cajero1', 'x', 'María López', 'cashier'),
('cajero2', 'x', 'Carlos Ruiz', 'cashier');
INSERT INTO stores (code, name, address, phone, tax_id) VALUES
('T001', 'Tienda Central', 'Av. Principal 100, Lima', '01-400-1000', '20123456789');
INSERT INTO cash_registers (store_id, code, name) VALUES
(1, 'CAJA01', 'Caja Principal'),
(1, 'CAJA02', 'Caja Express');
INSERT INTO warehouses (store_id, code, name, sap_whs_code) VALUES
(1, 'ALM01', 'Almacén Tienda', '01'),
(1, 'ALM02', 'Almacén Reserva', '02');
INSERT INTO categories (code, name) VALUES
('ELEC','Electrónica'),('HOGAR','Hogar'),('ALIM','Alimentos'),('ROPA','Ropa'),('OTROS','Otros');
INSERT INTO products (sku, barcode, name, category_id, unit_price, tax_rate, cost) VALUES
('P-1001','7750001001001','Audífonos Bluetooth Pro',1,89.90,19,45),
('P-1002','7750001001002','Cargador USB-C 65W',1,49.90,19,22),
('P-1003','7750001001003','Mouse Inalámbrico',1,35.00,19,15),
('P-2001','7750002001001','Vaso Térmico 500ml',2,29.90,19,12),
('P-2002','7750002001002','Set Cubiertos Acero',2,45.00,19,20),
('P-3001','7750003001001','Café Molido 250g',3,18.50,19,8),
('P-3002','7750003001002','Galletas Premium 200g',3,8.90,19,3.5),
('P-4001','7750004001001','Polo Algodón M',4,39.90,19,18),
('P-4002','7750004001002','Gorra Deportiva',4,25.00,19,10),
('P-5001','7750005001001','Bolígrafo Gel Negro',5,3.50,19,1),
('P-5002','7750005001002','Cuaderno A5',5,7.90,19,3),
('P-1004','7750001001004','Teclado Mecánico RGB',1,159.00,19,80);
INSERT INTO inventory (warehouse_id, product_id, quantity) VALUES
(1,1,50),(1,2,80),(1,3,60),(1,4,40),(1,5,30),(1,6,100),
(1,7,120),(1,8,45),(1,9,55),(1,10,200),(1,11,90),(1,12,25);
INSERT INTO customers (card_code, card_name, tax_id, email, phone, address, credit_limit) VALUES
('C0001','Cliente Contado','00000000000','contado@pos.local','','Mostrador',0),
('C0002','Comercial Andes SAC','20555666777','ventas@andes.pe','999111222','Jr. Comercio 50',5000),
('C0003','Juan Pérez','10444555666','juan.perez@mail.com','988777666','Av. Lima 200',1000),
('C0004','Distribuidora Norte EIRL','20111222333','compras@norte.pe','977666555','Calle Norte 15',10000);
INSERT INTO doc_sequences (doc_type, prefix, next_number) VALUES
('invoice','FV',1),('credit_note','NC',1),('payment','PR',1),('inv_opening','AI',1);
INSERT INTO b1_settings (id, enabled, base_url, company_db, user_name, password, warehouse, tax_code, insecure_tls, language)
VALUES (1, 1, 'https://SAPSERVER:50000/b1s/v1', 'SBOWI', 'manager', 'manager', '01', 'IVA', 1, 25);
`
	if _, err := db.Exec(seed); err != nil {
		log.Fatalf("seed sqlite: %v", err)
	}
}
