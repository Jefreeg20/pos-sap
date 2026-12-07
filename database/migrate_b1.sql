USE pos_sap;

-- Campos de integración SAP B1
ALTER TABLE documents
  ADD COLUMN IF NOT EXISTS sap_doc_entry INT NULL,
  ADD COLUMN IF NOT EXISTS sap_doc_num INT NULL,
  ADD COLUMN IF NOT EXISTS sap_sync_status VARCHAR(20) DEFAULT 'pending',
  ADD COLUMN IF NOT EXISTS sap_sync_error TEXT NULL;

ALTER TABLE payments
  ADD COLUMN IF NOT EXISTS sap_doc_entry INT NULL,
  ADD COLUMN IF NOT EXISTS sap_doc_num INT NULL,
  ADD COLUMN IF NOT EXISTS sap_sync_status VARCHAR(20) DEFAULT 'pending',
  ADD COLUMN IF NOT EXISTS sap_sync_error TEXT NULL;

ALTER TABLE inventory_openings
  ADD COLUMN IF NOT EXISTS sap_doc_entry INT NULL,
  ADD COLUMN IF NOT EXISTS sap_sync_status VARCHAR(20) DEFAULT 'pending',
  ADD COLUMN IF NOT EXISTS sap_sync_error TEXT NULL;

ALTER TABLE warehouses
  ADD COLUMN IF NOT EXISTS sap_whs_code VARCHAR(20) NULL;

UPDATE warehouses SET sap_whs_code = code WHERE sap_whs_code IS NULL;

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

INSERT IGNORE INTO b1_settings (id, enabled) VALUES (1, 0);

CREATE TABLE IF NOT EXISTS b1_sync_log (
  id INT AUTO_INCREMENT PRIMARY KEY,
  action VARCHAR(60) NOT NULL,
  message TEXT,
  ok TINYINT(1) DEFAULT 1,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
