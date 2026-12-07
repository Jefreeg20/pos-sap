package sapb1

import (
	"encoding/json"
	"fmt"
	"time"
)

type DocLineIn struct {
	ItemCode  string
	Quantity  float64
	UnitPrice float64
	Discount  float64
	Warehouse string
	TaxCode   string
	// Relación mapa SAP B1 (pedido 17 / cotización 23)
	BaseType  int
	BaseEntry int
	BaseLine  int
}

type InvoiceIn struct {
	CardCode    string
	Comments    string
	DocDate     time.Time
	NumAtCard   string
	Lines       []DocLineIn
}

type PaymentIn struct {
	CardCode      string
	DocDate       time.Time
	CashSum       float64
	TransferSum   float64
	CreditSum     float64
	CashAccount   string
	TransferAcct  string
	CreditAcct    string
	TransferRef   string
	InvoiceDocEntry int
	InvoiceTotal    float64
}

type PostedDoc struct {
	DocEntry int    `json:"DocEntry"`
	DocNum   int    `json:"DocNum"`
}

// ItemRequiresSerialOrBatch indica si el artículo exige serie/lote en SAP (no apto para POS).
func (c *Client) ItemRequiresSerialOrBatch(itemCode string) (bool, string, error) {
	path := fmt.Sprintf("/Items('%s')?$select=ItemCode,ItemName,ManageSerialNumbers,ManageBatchNumbers", itemCode)
	data, _, err := c.Do("GET", path, nil)
	if err != nil {
		return false, "", err
	}
	var it struct {
		ItemCode            string `json:"ItemCode"`
		ItemName            string `json:"ItemName"`
		ManageSerialNumbers string `json:"ManageSerialNumbers"`
		ManageBatchNumbers  string `json:"ManageBatchNumbers"`
	}
	if err := json.Unmarshal(data, &it); err != nil {
		return false, "", err
	}
	if it.ManageSerialNumbers == "tYES" {
		return true, "serie", nil
	}
	if it.ManageBatchNumbers == "tYES" {
		return true, "lote", nil
	}
	return false, "", nil
}

func (c *Client) PostInvoice(in InvoiceIn) (*PostedDoc, error) {
	c.EnsurePartnerRate(in.CardCode, in.DocDate)

	// Bloquear líneas con serie/lote antes de postear (evita "Sin DocNum")
	for _, l := range in.Lines {
		need, kind, err := c.ItemRequiresSerialOrBatch(l.ItemCode)
		if err != nil {
			continue // si no se puede consultar, dejar que SAP responda
		}
		if need {
			return nil, fmt.Errorf("artículo %s requiere número de %s en SAP; el POS no gestiona serie/lote — quite ese producto del carrito", l.ItemCode, kind)
		}
	}

	wh := c.Warehouse()
	tax := c.TaxCode()
	lines := make([]map[string]interface{}, 0, len(in.Lines))
	for _, l := range in.Lines {
		w := l.Warehouse
		if w == "" {
			w = wh
		}
		line := map[string]interface{}{
			"ItemCode":        l.ItemCode,
			"Quantity":        l.Quantity,
			"UnitPrice":       l.UnitPrice,
			"DiscountPercent": l.Discount,
			"WarehouseCode":   w,
		}
		// Chile/SBOWI: Sales Tax Code en TaxCode (no VatGroup UE)
		t := c.ResolveLineTaxCode(l.TaxCode)
		if t == "" {
			t = tax
		}
		if t != "" {
			line["TaxCode"] = t
		}
		// BaseType/BaseEntry/BaseLine → aparece en Mapa de relaciones SAP B1
		if l.BaseType > 0 && l.BaseEntry > 0 {
			line["BaseType"] = l.BaseType
			line["BaseEntry"] = l.BaseEntry
			line["BaseLine"] = l.BaseLine
		}
		lines = append(lines, line)
	}
	payload := map[string]interface{}{
		"CardCode":      in.CardCode,
		"DocDate":       in.DocDate.Format("2006-01-02"),
		"DocDueDate":    in.DocDate.Format("2006-01-02"),
		"Comments":      in.Comments,
		"NumAtCard":     in.NumAtCard,
		"DocumentLines": lines,
	}
	data, _, err := c.Do("POST", "/Invoices", payload)
	if err != nil {
		return nil, fmt.Errorf("post Invoice B1: %w", err)
	}
	var out PostedDoc
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	// Asegurar DocNum real desde SAP (a veces el POST no lo trae completo)
	if out.DocEntry > 0 && out.DocNum == 0 {
		if fresh, err2 := c.GetInvoiceDocNums(out.DocEntry); err2 == nil && fresh != nil {
			out.DocNum = fresh.DocNum
			if fresh.DocEntry > 0 {
				out.DocEntry = fresh.DocEntry
			}
		}
	}
	return &out, nil
}

func (c *Client) GetInvoiceDocNums(docEntry int) (*PostedDoc, error) {
	data, _, err := c.Do("GET", fmt.Sprintf("/Invoices(%d)?$select=DocEntry,DocNum", docEntry), nil)
	if err != nil {
		return nil, err
	}
	var out PostedDoc
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetInvoiceDocTotal lee el total real de la factura en SAP (fuente de verdad para cerrar el pago).
func (c *Client) GetInvoiceDocTotal(docEntry int) (float64, error) {
	data, _, err := c.Do("GET", fmt.Sprintf("/Invoices(%d)?$select=DocEntry,DocTotal", docEntry), nil)
	if err != nil {
		return 0, err
	}
	var out struct {
		DocEntry int     `json:"DocEntry"`
		DocTotal float64 `json:"DocTotal"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return 0, err
	}
	return out.DocTotal, nil
}

func (c *Client) PostCreditNote(in InvoiceIn, baseDocEntry int) (*PostedDoc, error) {
	c.EnsurePartnerRate(in.CardCode, in.DocDate)
	wh := c.Warehouse()
	tax := c.TaxCode()
	lines := make([]map[string]interface{}, 0, len(in.Lines))
	for i, l := range in.Lines {
		w := l.Warehouse
		if w == "" {
			w = wh
		}
		line := map[string]interface{}{
			"ItemCode":        l.ItemCode,
			"Quantity":        l.Quantity,
			"UnitPrice":       l.UnitPrice,
			"DiscountPercent": l.Discount,
			"WarehouseCode":   w,
		}
		t := c.ResolveLineTaxCode(l.TaxCode)
		if t == "" {
			t = tax
		}
		if t != "" {
			line["TaxCode"] = t
		}
		if baseDocEntry > 0 {
			line["BaseType"] = 13 // A/R Invoice
			line["BaseEntry"] = baseDocEntry
			line["BaseLine"] = i
		}
		lines = append(lines, line)
	}
	payload := map[string]interface{}{
		"CardCode":      in.CardCode,
		"DocDate":       in.DocDate.Format("2006-01-02"),
		"Comments":      in.Comments,
		"NumAtCard":     in.NumAtCard,
		"DocumentLines": lines,
	}
	data, _, err := c.Do("POST", "/CreditNotes", payload)
	if err != nil {
		return nil, fmt.Errorf("post CreditNote B1: %w", err)
	}
	var out PostedDoc
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PostIncomingPayment(in PaymentIn) (*PostedDoc, error) {
	c.EnsurePartnerRate(in.CardCode, in.DocDate)
	partnerCur := c.PartnerCurrency(in.CardCode)
	localCur := c.LocalCurrency()
	if localCur == "" {
		localCur = "CLP"
	}
	docCur := partnerCur
	if docCur == "" || docCur == "##" {
		docCur = localCur
	}

	payload := map[string]interface{}{
		"CardCode":    in.CardCode,
		"DocDate":     in.DocDate.Format("2006-01-02"),
		"DocCurrency": docCur,
		"Remarks":     "POS · Pago recibido",
	}
	// Efectivo: la cuenta de caja DEBE coincidir con la moneda del documento
	if in.CashSum > 0 {
		payload["CashSum"] = in.CashSum
		cashAcct := in.CashAccount
		if cashAcct == "" || cashAcct == "_SYS00000000001" {
			cashAcct = c.CashAccountForCurrency(docCur)
		}
		if cashAcct == "" {
			return nil, fmt.Errorf("sin cuenta de caja para moneda %s (configure B1_CASH_ACCOUNT o use cliente CLP/##)", docCur)
		}
		payload["CashAccount"] = cashAcct
	}
	// Transferencia
	if in.TransferSum > 0 {
		payload["TransferSum"] = in.TransferSum
		if in.TransferAcct != "" {
			payload["TransferAccount"] = in.TransferAcct
		}
		payload["TransferReference"] = in.TransferRef
		payload["TransferDate"] = in.DocDate.Format("2006-01-02")
	}
	// Tarjeta
	if in.CreditSum > 0 {
		cardLine := map[string]interface{}{
			"CreditCard":       1,
			"CreditCardNumber": "****",
			"CardValidUntil":   "2099-12-31",
			"VoucherNum":       "POS",
			"CreditSum":        in.CreditSum,
		}
		if in.CreditAcct != "" {
			cardLine["CreditAcct"] = in.CreditAcct
		}
		payload["PaymentCreditCards"] = []map[string]interface{}{cardLine}
	}
	// Aplicar a Factura deudor (A/R Invoice)
	if in.InvoiceDocEntry > 0 {
		payload["PaymentInvoices"] = []map[string]interface{}{
			{
				"LineNum":     0,
				"DocEntry":    in.InvoiceDocEntry,
				"SumApplied":  in.InvoiceTotal,
				"InvoiceType": "it_Invoice",
			},
		}
	}
	data, _, err := c.Do("POST", "/IncomingPayments", payload)
	if err != nil {
		return nil, fmt.Errorf("post IncomingPayment B1: %w", err)
	}
	var out PostedDoc
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PostGoodsReceipt(comments string, lines []DocLineIn) (*PostedDoc, error) {
	wh := c.Warehouse()
	docLines := make([]map[string]interface{}, 0, len(lines))
	for _, l := range lines {
		w := l.Warehouse
		if w == "" {
			w = wh
		}
		docLines = append(docLines, map[string]interface{}{
			"ItemCode":      l.ItemCode,
			"Quantity":      l.Quantity,
			"UnitPrice":     l.UnitPrice,
			"WarehouseCode": w,
		})
	}
	payload := map[string]interface{}{
		"Comments":      comments,
		"DocumentLines": docLines,
	}
	data, _, err := c.Do("POST", "/InventoryGenEntries", payload)
	if err != nil {
		return nil, fmt.Errorf("post InventoryGenEntries B1: %w", err)
	}
	var out PostedDoc
	_ = json.Unmarshal(data, &out)
	return &out, nil
}
