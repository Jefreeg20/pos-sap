package sapb1

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Object types SAP B1 (mapa de relaciones)
const (
	ObjSalesOrder      = 17
	ObjSalesQuotation  = 23
	ObjARInvoice       = 13
)

type SalesDocSummary struct {
	DocType  string  `json:"docType"` // order | quotation
	DocEntry int     `json:"docEntry"`
	DocNum   int     `json:"docNum"`
	CardCode string  `json:"cardCode"`
	CardName string  `json:"cardName"`
	DocDate  string  `json:"docDate"`
	DocTotal float64 `json:"docTotal"`
	Status   string  `json:"status"`
}

type SalesDocLine struct {
	LineNum     int     `json:"lineNum"`
	ItemCode    string  `json:"itemCode"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	OpenQty     float64 `json:"openQty"`
	UnitPrice   float64 `json:"unitPrice"`
	DiscountPct float64 `json:"discountPct"`
	Warehouse   string  `json:"warehouse"`
	TaxCode     string  `json:"taxCode"`
}

type SalesDocDetail struct {
	SalesDocSummary
	BaseType int            `json:"baseType"` // 17 order / 23 quotation
	Lines    []SalesDocLine `json:"lines"`
}

// SearchSalesDocs lista pedidos/cotizaciones. status: open | closed | all
func (c *Client) SearchSalesDocs(docType, q, status string) ([]SalesDocSummary, error) {
	endpoint, label, err := salesEndpoint(docType)
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("$select", "DocEntry,DocNum,CardCode,CardName,DocDate,DocTotal,DocumentStatus")
	params.Set("$orderby", "DocEntry desc")
	params.Set("$top", "50")
	status = strings.ToLower(strings.TrimSpace(status))
	var parts []string
	switch status {
	case "closed", "cerrado", "cerrados":
		parts = append(parts, "DocumentStatus eq 'bost_Close'")
	case "all", "todos", "*":
		// sin filtro de estado
	default: // open
		parts = append(parts, "DocumentStatus eq 'bost_Open'")
	}
	q = strings.TrimSpace(q)
	if q != "" {
		esc := strings.ReplaceAll(q, "'", "''")
		if n, err := strconv.Atoi(esc); err == nil {
			parts = append(parts, fmt.Sprintf("(DocNum eq %d or contains(CardCode,'%s') or contains(CardName,'%s'))", n, esc, esc))
		} else {
			parts = append(parts, fmt.Sprintf("(contains(CardCode,'%s') or contains(CardName,'%s'))", esc, esc))
		}
	}
	if len(parts) > 0 {
		params.Set("$filter", strings.Join(parts, " and "))
	}
	data, _, err := c.Do("GET", "/"+endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("buscar %s B1: %w", label, err)
	}
	var wrap odataList
	_ = json.Unmarshal(data, &wrap)
	var raw []struct {
		DocEntry        int     `json:"DocEntry"`
		DocNum          int     `json:"DocNum"`
		CardCode        string  `json:"CardCode"`
		CardName        string  `json:"CardName"`
		DocDate         string  `json:"DocDate"`
		DocTotal        float64 `json:"DocTotal"`
		DocumentStatus  string  `json:"DocumentStatus"`
	}
	if wrap.Value != nil {
		_ = json.Unmarshal(wrap.Value, &raw)
	} else {
		_ = json.Unmarshal(data, &raw)
	}
	out := make([]SalesDocSummary, 0, len(raw))
	for _, r := range raw {
		out = append(out, SalesDocSummary{
			DocType: docType, DocEntry: r.DocEntry, DocNum: r.DocNum,
			CardCode: r.CardCode, CardName: r.CardName, DocDate: r.DocDate,
			DocTotal: r.DocTotal, Status: r.DocumentStatus,
		})
	}
	return out, nil
}

func (c *Client) GetSalesDoc(docType string, docEntry int) (*SalesDocDetail, error) {
	endpoint, label, err := salesEndpoint(docType)
	if err != nil {
		return nil, err
	}
	baseType := ObjSalesOrder
	if docType == "quotation" {
		baseType = ObjSalesQuotation
	}
	path := fmt.Sprintf("/%s(%d)", endpoint, docEntry)
	data, _, err := c.Do("GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("obtener %s B1: %w", label, err)
	}
	var raw struct {
		DocEntry       int     `json:"DocEntry"`
		DocNum         int     `json:"DocNum"`
		CardCode       string  `json:"CardCode"`
		CardName       string  `json:"CardName"`
		DocDate        string  `json:"DocDate"`
		DocTotal       float64 `json:"DocTotal"`
		DocumentStatus string  `json:"DocumentStatus"`
		DocumentLines  []struct {
			LineNum         int     `json:"LineNum"`
			ItemCode        string  `json:"ItemCode"`
			ItemDescription string  `json:"ItemDescription"`
			Quantity        float64 `json:"Quantity"`
			OpenQuantity    float64 `json:"OpenQuantity"`
			RemainingOpenQuantity float64 `json:"RemainingOpenQuantity"`
			Price           float64 `json:"Price"`
			UnitPrice       float64 `json:"UnitPrice"`
			DiscountPercent float64 `json:"DiscountPercent"`
			WarehouseCode   string  `json:"WarehouseCode"`
			TaxCode         string  `json:"TaxCode"`
			LineStatus      string  `json:"LineStatus"`
		} `json:"DocumentLines"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	detail := &SalesDocDetail{
		SalesDocSummary: SalesDocSummary{
			DocType: docType, DocEntry: raw.DocEntry, DocNum: raw.DocNum,
			CardCode: raw.CardCode, CardName: raw.CardName, DocDate: raw.DocDate,
			DocTotal: raw.DocTotal, Status: raw.DocumentStatus,
		},
		BaseType: baseType,
	}
	for _, l := range raw.DocumentLines {
		if l.LineStatus == "bost_Close" {
			continue
		}
		open := l.OpenQuantity
		if open <= 0 {
			open = l.RemainingOpenQuantity
		}
		if open <= 0 {
			open = l.Quantity
		}
		if open <= 0 || l.ItemCode == "" {
			continue
		}
		price := l.UnitPrice
		if price == 0 {
			price = l.Price
		}
		detail.Lines = append(detail.Lines, SalesDocLine{
			LineNum: l.LineNum, ItemCode: l.ItemCode, Description: l.ItemDescription,
			Quantity: open, OpenQty: open, UnitPrice: price, DiscountPct: l.DiscountPercent,
			Warehouse: l.WarehouseCode, TaxCode: l.TaxCode,
		})
	}
	return detail, nil
}

func salesEndpoint(docType string) (endpoint, label string, err error) {
	switch strings.ToLower(docType) {
	case "order", "orders", "pedido", "pedidos":
		return "Orders", "pedido", nil
	case "quotation", "quotations", "quote", "cotizacion", "cotización", "cotizaciones":
		return "Quotations", "cotización", nil
	default:
		return "", "", fmt.Errorf("tipo inválido (use order o quotation)")
	}
}

func NormalizeSalesDocType(docType string) string {
	switch strings.ToLower(docType) {
	case "order", "orders", "pedido", "pedidos":
		return "order"
	case "quotation", "quotations", "quote", "cotizacion", "cotización", "cotizaciones":
		return "quotation"
	default:
		return ""
	}
}
