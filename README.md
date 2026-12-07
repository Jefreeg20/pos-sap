# POS SAP Business One — Web Client (Go + OpenUI5 + MySQL)

Punto de venta estilo **SAP Fiori / SAP B1 Web Client**, inspirado en soluciones POS para SAP Business One.

## Funcionalidades

| Módulo | Descripción |
|--------|-------------|
| **Factura de deudores** | Venta POS con líneas, IGV, stock y cobro |
| **Pago recibido** | Incoming Payment sobre facturas abiertas |
| **Apertura / cierre de caja** | Sesión de caja con arqueo y diferencia |
| **Apertura inventario** | Carga / ajuste de stock por almacén |
| **Devolución (Nota crédito)** | NC contra factura, reingresa stock |
| **Ticket 80mm** | Formato ticket térmico imprimible |
| **SAP B1 Service Layer** | Sync Items/BP + posteo Invoice / CreditNote / IncomingPayment |

## Stack

- **Backend:** Go 1.22 + Gorilla Mux + MySQL
- **Frontend:** OpenUI5 (tema `sap_horizon`) estilo Fiori
- **BD:** MySQL 8

## Arranque rápido

### 1. Base de datos

Con Docker:

```bash
docker compose up -d
```

O importa manualmente en MySQL:

```bash
mysql -u root -p < database/schema.sql
mysql -u root -p < database/seed.sql
```

### 2. Backend

```bash
cd backend
go mod tidy
go run .
```

Variables opcionales:

```
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=root
DB_NAME=pos_sap
B1_ENABLED=true
B1_URL=https://sap-server:50000/b1s/v1
B1_COMPANY_DB=SBODEMOCL
B1_USER=manager
B1_PASSWORD=****
B1_WAREHOUSE=01
B1_TAX_CODE=IGV
B1_INSECURE_TLS=true
```

### 3. Abrir la app

http://localhost:8090

**Usuario demo:** `cajero1` o `admin`  
**Clave:** `pos123`

## Integración SAP B1 (Service Layer)

1. Entra a **SAP B1 SL** en el menú  
2. Completa URL, Company DB, usuario y contraseña  
3. **Probar conexión**  
4. **Sync todo** (Items + stock + clientes)  
5. Al vender/devolver/pagar, el POS postea en B1:
   - `POST /Invoices` (Factura deudor)
   - `POST /IncomingPayments` (Pago recibido)
   - `POST /CreditNotes` (Nota crédito)
   - `POST /InventoryGenEntries` (Apertura inventario)

La venta local **no se bloquea** si B1 falla: queda en log y `sap_sync_status=error` para reintentar.

## Flujo recomendado

1. Iniciar sesión  
2. Configurar / sincronizar **SAP B1 SL**  
3. **Abrir caja** (monto inicial)  
4. **Punto de venta** → cobrar → factura + pago + **ticket 80mm**  
5. **Pago recibido** / **Devolución (NC)**  
6. **Cerrar caja**  

## Estructura

```
POS SAP/
├── backend/          # API Go
├── frontend/webapp/  # OpenUI5
├── database/         # schema.sql + seed.sql
└── docker-compose.yml
```

## API principal

- `POST /api/auth/login`
- `POST /api/cash/open` · `POST /api/cash/close`
- `POST /api/invoices` · `POST /api/credit-notes`
- `POST /api/payments`
- `POST /api/inventory/openings`
- `GET  /api/documents/{id}/ticket`
