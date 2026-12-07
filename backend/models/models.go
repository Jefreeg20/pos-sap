package models

import "time"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

type Store struct {
	ID      int    `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	TaxID   string `json:"taxId"`
}

type CashRegister struct {
	ID      int    `json:"id"`
	StoreID int    `json:"storeId"`
	Code    string `json:"code"`
	Name    string `json:"name"`
}

type CashSession struct {
	ID               int        `json:"id"`
	RegisterID       int        `json:"registerId"`
	RegisterCode     string     `json:"registerCode,omitempty"`
	RegisterName     string     `json:"registerName,omitempty"`
	UserID           int        `json:"userId"`
	UserName         string     `json:"userName,omitempty"`
	Status           string     `json:"status"`
	OpeningAmount    float64    `json:"openingAmount"`
	ClosingAmount    *float64   `json:"closingAmount,omitempty"`
	ExpectedAmount   *float64   `json:"expectedAmount,omitempty"`
	DifferenceAmount *float64   `json:"differenceAmount,omitempty"`
	OpenedAt         time.Time  `json:"openedAt"`
	ClosedAt         *time.Time `json:"closedAt,omitempty"`
	Notes            string     `json:"notes,omitempty"`
}

type Product struct {
	ID         int     `json:"id"`
	SKU        string  `json:"sku"`
	Barcode    string  `json:"barcode"`
	Name       string  `json:"name"`
	CategoryID int     `json:"categoryId"`
	Category   string  `json:"category,omitempty"`
	UnitPrice  float64 `json:"unitPrice"`
	TaxRate    float64 `json:"taxRate"`
	Stock      float64 `json:"stock"`
}

type Customer struct {
	ID          int     `json:"id"`
	CardCode    string  `json:"cardCode"`
	CardName    string  `json:"cardName"`
	TaxID       string  `json:"taxId"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	Address     string  `json:"address"`
	CreditLimit float64 `json:"creditLimit"`
	Balance     float64 `json:"balance"`
}

type DocumentLine struct {
	ID          int     `json:"id,omitempty"`
	LineNum     int     `json:"lineNum"`
	ProductID   int     `json:"productId"`
	SKU         string  `json:"sku,omitempty"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	TaxRate     float64 `json:"taxRate"`
	DiscountPct float64 `json:"discountPct"`
	LineTotal   float64 `json:"lineTotal"`
	SapBaseLine *int    `json:"sapBaseLine,omitempty"`
}

type Document struct {
	ID             int            `json:"id"`
	DocType        string         `json:"docType"`
	DocNumber      string         `json:"docNumber"`
	CustomerID     int            `json:"customerId"`
	CustomerCode   string         `json:"customerCode,omitempty"`
	CustomerName   string         `json:"customerName,omitempty"`
	CustomerTaxID  string         `json:"customerTaxId,omitempty"`
	StoreID        int            `json:"storeId"`
	StoreName      string         `json:"storeName,omitempty"`
	WarehouseID    int            `json:"warehouseId"`
	CashSessionID  *int           `json:"cashSessionId,omitempty"`
	UserID         int            `json:"userId"`
	UserName       string         `json:"userName,omitempty"`
	Status         string         `json:"status"`
	Subtotal       float64        `json:"subtotal"`
	TaxAmount      float64        `json:"taxAmount"`
	DiscountAmount float64        `json:"discountAmount"`
	Total          float64        `json:"total"`
	PaidAmount     float64        `json:"paidAmount"`
	Balance        float64        `json:"balance"`
	BaseDocID      *int           `json:"baseDocId,omitempty"`
	BaseDocNumber  string         `json:"baseDocNumber,omitempty"`
	Remarks        string         `json:"remarks,omitempty"`
	DocDate        time.Time      `json:"docDate"`
	SapDocEntry    *int           `json:"sapDocEntry,omitempty"`
	SapDocNum      *int           `json:"sapDocNum,omitempty"`
	SapSyncStatus  string         `json:"sapSyncStatus,omitempty"`
	SapSyncError   string         `json:"sapSyncError,omitempty"`
	Lines          []DocumentLine `json:"lines,omitempty"`
}

type Payment struct {
	ID             int       `json:"id"`
	PaymentNumber  string    `json:"paymentNumber"`
	CustomerID     int       `json:"customerId"`
	CustomerName   string    `json:"customerName,omitempty"`
	DocumentID     *int      `json:"documentId,omitempty"`
	DocNumber      string    `json:"docNumber,omitempty"`
	CashSessionID  *int      `json:"cashSessionId,omitempty"`
	UserID         int       `json:"userId"`
	UserName       string    `json:"userName,omitempty"`
	PaymentMethod  string    `json:"paymentMethod"`
	Amount         float64   `json:"amount"`
	ReceivedAmount float64   `json:"receivedAmount"`
	ChangeAmount   float64   `json:"changeAmount"`
	Reference      string    `json:"reference,omitempty"`
	PaymentDate    time.Time `json:"paymentDate"`
	SapDocEntry    *int      `json:"sapDocEntry,omitempty"`
	SapDocNum      *int      `json:"sapDocNum,omitempty"`
}

type InventoryItem struct {
	ProductID  int     `json:"productId"`
	SKU        string  `json:"sku"`
	Name       string  `json:"name"`
	Quantity   float64 `json:"quantity"`
	UnitCost   float64 `json:"unitCost"`
	UnitPrice  float64 `json:"unitPrice"`
}

type InventoryOpening struct {
	ID            int             `json:"id"`
	WarehouseID   int             `json:"warehouseId"`
	WarehouseName string          `json:"warehouseName,omitempty"`
	UserID        int             `json:"userId"`
	UserName      string          `json:"userName,omitempty"`
	DocNumber     string          `json:"docNumber"`
	Status        string          `json:"status"`
	Notes         string          `json:"notes,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	Lines         []InventoryItem `json:"lines,omitempty"`
}

type Warehouse struct {
	ID      int    `json:"id"`
	StoreID int    `json:"storeId"`
	Code    string `json:"code"`
	Name    string `json:"name"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type OpenCashRequest struct {
	RegisterID    int     `json:"registerId"`
	OpeningAmount float64 `json:"openingAmount"`
	Notes         string  `json:"notes"`
}

type CloseCashRequest struct {
	SessionID     int     `json:"sessionId"`
	ClosingAmount float64 `json:"closingAmount"`
	Notes         string  `json:"notes"`
}

type CreateInvoiceRequest struct {
	CustomerID    int            `json:"customerId"`
	WarehouseID   int            `json:"warehouseId"`
	CashSessionID *int           `json:"cashSessionId"`
	Remarks       string         `json:"remarks"`
	Lines         []DocumentLine `json:"lines"`
	Payment       *PaymentInput  `json:"payment,omitempty"`
	// Base SAP para Mapa de relaciones (pedido=order / cotización=quotation)
	BaseSapType  string `json:"baseSapType,omitempty"`  // order | quotation
	BaseSapEntry int    `json:"baseSapEntry,omitempty"` // DocEntry
	BaseSapNum   int    `json:"baseSapNum,omitempty"`   // DocNum
}

type PaymentInput struct {
	PaymentMethod  string  `json:"paymentMethod"`
	ReceivedAmount float64 `json:"receivedAmount"`
	Reference      string  `json:"reference"`
}

type CreateCreditNoteRequest struct {
	BaseDocID     int            `json:"baseDocId"`
	CashSessionID *int           `json:"cashSessionId"`
	Remarks       string         `json:"remarks"`
	Lines         []DocumentLine `json:"lines"`
}

type CreatePaymentRequest struct {
	CustomerID     int     `json:"customerId"`
	DocumentID     *int    `json:"documentId"`
	CashSessionID  *int    `json:"cashSessionId"`
	PaymentMethod  string  `json:"paymentMethod"`
	Amount         float64 `json:"amount"`
	ReceivedAmount float64 `json:"receivedAmount"`
	Reference      string  `json:"reference"`
}

type InventoryOpeningRequest struct {
	WarehouseID int             `json:"warehouseId"`
	Notes       string          `json:"notes"`
	Lines       []InventoryItem `json:"lines"`
}

type TicketData struct {
	Store         Store     `json:"store"`
	Document      Document  `json:"document"`
	Payment       *Payment  `json:"payment,omitempty"`
	Cashier       string    `json:"cashier"`
	PrintedAt     time.Time `json:"printedAt"`
}
