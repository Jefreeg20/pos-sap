CREATE DATABASE IF NOT EXISTS pos_sap CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE pos_sap;

-- Usuarios / cajeros
CREATE TABLE IF NOT EXISTS users (
  id INT AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(50) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  full_name VARCHAR(120) NOT NULL,
  role ENUM('admin','cashier','supervisor') DEFAULT 'cashier',
  active TINYINT(1) DEFAULT 1,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Sucursales / tiendas
CREATE TABLE IF NOT EXISTS stores (
  id INT AUTO_INCREMENT PRIMARY KEY,
  code VARCHAR(20) NOT NULL UNIQUE,
  name VARCHAR(120) NOT NULL,
  address VARCHAR(255),
  phone VARCHAR(40),
  tax_id VARCHAR(40),
  active TINYINT(1) DEFAULT 1
);

-- Cajas registradoras
CREATE TABLE IF NOT EXISTS cash_registers (
  id INT AUTO_INCREMENT PRIMARY KEY,
  store_id INT NOT NULL,
  code VARCHAR(20) NOT NULL,
  name VARCHAR(80) NOT NULL,
  active TINYINT(1) DEFAULT 1,
  UNIQUE KEY uk_register (store_id, code),
  FOREIGN KEY (store_id) REFERENCES stores(id)
);

-- Sesiones de caja (apertura / cierre)
CREATE TABLE IF NOT EXISTS cash_sessions (
  id INT AUTO_INCREMENT PRIMARY KEY,
  register_id INT NOT NULL,
  user_id INT NOT NULL,
  status ENUM('open','closed') DEFAULT 'open',
  opening_amount DECIMAL(14,2) NOT NULL DEFAULT 0,
  closing_amount DECIMAL(14,2) NULL,
  expected_amount DECIMAL(14,2) NULL,
  difference_amount DECIMAL(14,2) NULL,
  opened_at DATETIME NOT NULL,
  closed_at DATETIME NULL,
  notes TEXT,
  FOREIGN KEY (register_id) REFERENCES cash_registers(id),
  FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Categorías de producto
CREATE TABLE IF NOT EXISTS categories (
  id INT AUTO_INCREMENT PRIMARY KEY,
  code VARCHAR(30) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL
);

-- Productos (estilo SAP B1 Items)
CREATE TABLE IF NOT EXISTS products (
  id INT AUTO_INCREMENT PRIMARY KEY,
  sku VARCHAR(40) NOT NULL UNIQUE,
  barcode VARCHAR(60),
  name VARCHAR(200) NOT NULL,
  category_id INT,
  unit_price DECIMAL(14,2) NOT NULL DEFAULT 0,
  tax_rate DECIMAL(5,2) NOT NULL DEFAULT 18.00,
  cost DECIMAL(14,2) DEFAULT 0,
  active TINYINT(1) DEFAULT 1,
  FOREIGN KEY (category_id) REFERENCES categories(id)
);

-- Almacenes
CREATE TABLE IF NOT EXISTS warehouses (
  id INT AUTO_INCREMENT PRIMARY KEY,
  store_id INT NOT NULL,
  code VARCHAR(20) NOT NULL,
  name VARCHAR(100) NOT NULL,
  sap_whs_code VARCHAR(20) NULL,
  UNIQUE KEY uk_wh (store_id, code),
  FOREIGN KEY (store_id) REFERENCES stores(id)
);

-- Stock por almacén
CREATE TABLE IF NOT EXISTS inventory (
  id INT AUTO_INCREMENT PRIMARY KEY,
  warehouse_id INT NOT NULL,
  product_id INT NOT NULL,
  quantity DECIMAL(14,3) NOT NULL DEFAULT 0,
  UNIQUE KEY uk_inv (warehouse_id, product_id),
  FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
  FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Apertura / ajuste de inventario
CREATE TABLE IF NOT EXISTS inventory_openings (
  id INT AUTO_INCREMENT PRIMARY KEY,
  warehouse_id INT NOT NULL,
  user_id INT NOT NULL,
  doc_number VARCHAR(30) NOT NULL UNIQUE,
  status ENUM('draft','posted') DEFAULT 'posted',
  notes TEXT,
  sap_doc_entry INT NULL,
  sap_sync_status VARCHAR(20) DEFAULT 'pending',
  sap_sync_error TEXT NULL,
  created_at DATETIME NOT NULL,
  FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
  FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS inventory_opening_lines (
  id INT AUTO_INCREMENT PRIMARY KEY,
  opening_id INT NOT NULL,
  product_id INT NOT NULL,
  quantity DECIMAL(14,3) NOT NULL,
  unit_cost DECIMAL(14,2) DEFAULT 0,
  FOREIGN KEY (opening_id) REFERENCES inventory_openings(id),
  FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Clientes (Business Partners SAP B1)
CREATE TABLE IF NOT EXISTS customers (
  id INT AUTO_INCREMENT PRIMARY KEY,
  card_code VARCHAR(30) NOT NULL UNIQUE,
  card_name VARCHAR(200) NOT NULL,
  tax_id VARCHAR(40),
  email VARCHAR(120),
  phone VARCHAR(40),
  address VARCHAR(255),
  credit_limit DECIMAL(14,2) DEFAULT 0,
  balance DECIMAL(14,2) DEFAULT 0,
  active TINYINT(1) DEFAULT 1
);

-- Documentos de venta: Factura deudor / Nota crédito
CREATE TABLE IF NOT EXISTS documents (
  id INT AUTO_INCREMENT PRIMARY KEY,
  doc_type ENUM('invoice','credit_note') NOT NULL,
  doc_number VARCHAR(30) NOT NULL UNIQUE,
  customer_id INT NOT NULL,
  store_id INT NOT NULL,
  warehouse_id INT NOT NULL,
  cash_session_id INT,
  user_id INT NOT NULL,
  status ENUM('open','paid','cancelled','credited') DEFAULT 'open',
  subtotal DECIMAL(14,2) NOT NULL DEFAULT 0,
  tax_amount DECIMAL(14,2) NOT NULL DEFAULT 0,
  discount_amount DECIMAL(14,2) NOT NULL DEFAULT 0,
  total DECIMAL(14,2) NOT NULL DEFAULT 0,
  paid_amount DECIMAL(14,2) NOT NULL DEFAULT 0,
  balance DECIMAL(14,2) NOT NULL DEFAULT 0,
  base_doc_id INT NULL COMMENT 'Factura origen para nota crédito',
  remarks TEXT,
  doc_date DATETIME NOT NULL,
  sap_doc_entry INT NULL,
  sap_doc_num INT NULL,
  sap_sync_status VARCHAR(20) DEFAULT 'pending',
  sap_sync_error TEXT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (customer_id) REFERENCES customers(id),
  FOREIGN KEY (store_id) REFERENCES stores(id),
  FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
  FOREIGN KEY (cash_session_id) REFERENCES cash_sessions(id),
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (base_doc_id) REFERENCES documents(id)
);

CREATE TABLE IF NOT EXISTS document_lines (
  id INT AUTO_INCREMENT PRIMARY KEY,
  document_id INT NOT NULL,
  line_num INT NOT NULL,
  product_id INT NOT NULL,
  description VARCHAR(200) NOT NULL,
  quantity DECIMAL(14,3) NOT NULL,
  unit_price DECIMAL(14,2) NOT NULL,
  tax_rate DECIMAL(5,2) NOT NULL DEFAULT 18.00,
  discount_pct DECIMAL(5,2) DEFAULT 0,
  line_total DECIMAL(14,2) NOT NULL,
  FOREIGN KEY (document_id) REFERENCES documents(id),
  FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Pagos recibidos
CREATE TABLE IF NOT EXISTS payments (
  id INT AUTO_INCREMENT PRIMARY KEY,
  payment_number VARCHAR(30) NOT NULL UNIQUE,
  customer_id INT NOT NULL,
  document_id INT,
  cash_session_id INT,
  user_id INT NOT NULL,
  payment_method ENUM('cash','card','transfer','mixed','other') NOT NULL DEFAULT 'cash',
  amount DECIMAL(14,2) NOT NULL,
  received_amount DECIMAL(14,2) NOT NULL,
  change_amount DECIMAL(14,2) NOT NULL DEFAULT 0,
  reference VARCHAR(80),
  payment_date DATETIME NOT NULL,
  sap_doc_entry INT NULL,
  sap_doc_num INT NULL,
  sap_sync_status VARCHAR(20) DEFAULT 'pending',
  sap_sync_error TEXT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (customer_id) REFERENCES customers(id),
  FOREIGN KEY (document_id) REFERENCES documents(id),
  FOREIGN KEY (cash_session_id) REFERENCES cash_sessions(id),
  FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Movimientos de caja
CREATE TABLE IF NOT EXISTS cash_movements (
  id INT AUTO_INCREMENT PRIMARY KEY,
  cash_session_id INT NOT NULL,
  movement_type ENUM('in','out','sale','refund') NOT NULL,
  amount DECIMAL(14,2) NOT NULL,
  description VARCHAR(200),
  reference_id INT,
  created_at DATETIME NOT NULL,
  FOREIGN KEY (cash_session_id) REFERENCES cash_sessions(id)
);

-- Secuencias de documentos
CREATE TABLE IF NOT EXISTS doc_sequences (
  doc_type VARCHAR(30) PRIMARY KEY,
  prefix VARCHAR(10) NOT NULL,
  next_number INT NOT NULL DEFAULT 1
);

-- Integración SAP Business One Service Layer
CREATE TABLE IF NOT EXISTS b1_settings (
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
  tax_code VARCHAR(20) DEFAULT 'IGV',
  insecure_tls TINYINT(1) DEFAULT 1,
  language INT DEFAULT 25,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS b1_sync_log (
  id INT AUTO_INCREMENT PRIMARY KEY,
  action VARCHAR(60) NOT NULL,
  message TEXT,
  ok TINYINT(1) DEFAULT 1,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
