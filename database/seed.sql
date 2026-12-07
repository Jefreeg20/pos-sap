USE pos_sap;

INSERT INTO users (username, password_hash, full_name, role) VALUES
('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Administrador POS', 'admin'),
('cajero1', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'María López', 'cashier'),
('cajero2', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Carlos Ruiz', 'cashier');
-- password: pos123

INSERT INTO stores (code, name, address, phone, tax_id) VALUES
('T001', 'Tienda Central', 'Av. Principal 100, Lima', '01-400-1000', '20123456789');

INSERT INTO cash_registers (store_id, code, name) VALUES
(1, 'CAJA01', 'Caja Principal'),
(1, 'CAJA02', 'Caja Express');

INSERT INTO warehouses (store_id, code, name, sap_whs_code) VALUES
(1, 'ALM01', 'Almacén Tienda', '01'),
(1, 'ALM02', 'Almacén Reserva', '02');

INSERT IGNORE INTO b1_settings (id, enabled, warehouse, tax_code, insecure_tls, language)
VALUES (1, 0, '01', 'IGV', 1, 25);

INSERT INTO categories (code, name) VALUES
('ELEC', 'Electrónica'),
('HOGAR', 'Hogar'),
('ALIM', 'Alimentos'),
('ROPA', 'Ropa'),
('OTROS', 'Otros');

INSERT INTO products (sku, barcode, name, category_id, unit_price, tax_rate, cost) VALUES
('P-1001', '7750001001001', 'Audífonos Bluetooth Pro', 1, 89.90, 18.00, 45.00),
('P-1002', '7750001001002', 'Cargador USB-C 65W', 1, 49.90, 18.00, 22.00),
('P-1003', '7750001001003', 'Mouse Inalámbrico', 1, 35.00, 18.00, 15.00),
('P-2001', '7750002001001', 'Vaso Térmico 500ml', 2, 29.90, 18.00, 12.00),
('P-2002', '7750002001002', 'Set Cubiertos Acero', 2, 45.00, 18.00, 20.00),
('P-3001', '7750003001001', 'Café Molido 250g', 3, 18.50, 18.00, 8.00),
('P-3002', '7750003001002', 'Galletas Premium 200g', 3, 8.90, 18.00, 3.50),
('P-4001', '7750004001001', 'Polo Algodón M', 4, 39.90, 18.00, 18.00),
('P-4002', '7750004001002', 'Gorra Deportiva', 4, 25.00, 18.00, 10.00),
('P-5001', '7750005001001', 'Bolígrafo Gel Negro', 5, 3.50, 18.00, 1.00),
('P-5002', '7750005001002', 'Cuaderno A5', 5, 7.90, 18.00, 3.00),
('P-1004', '7750001001004', 'Teclado Mecánico RGB', 1, 159.00, 18.00, 80.00);

INSERT INTO inventory (warehouse_id, product_id, quantity) VALUES
(1, 1, 50), (1, 2, 80), (1, 3, 60), (1, 4, 40),
(1, 5, 30), (1, 6, 100), (1, 7, 120), (1, 8, 45),
(1, 9, 55), (1, 10, 200), (1, 11, 90), (1, 12, 25);

INSERT INTO customers (card_code, card_name, tax_id, email, phone, address, credit_limit) VALUES
('C0001', 'Cliente Contado', '00000000000', 'contado@pos.local', '', 'Mostrador', 0),
('C0002', 'Comercial Andes SAC', '20555666777', 'ventas@andes.pe', '999111222', 'Jr. Comercio 50', 5000),
('C0003', 'Juan Pérez', '10444555666', 'juan.perez@mail.com', '988777666', 'Av. Lima 200', 1000),
('C0004', 'Distribuidora Norte EIRL', '20111222333', 'compras@norte.pe', '977666555', 'Calle Norte 15', 10000);

INSERT INTO doc_sequences (doc_type, prefix, next_number) VALUES
('invoice', 'FV', 1),
('credit_note', 'NC', 1),
('payment', 'PR', 1),
('inv_opening', 'AI', 1);
