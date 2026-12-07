package sapb1

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"

	"pos-sap/database"
)

type ItemDTO struct {
	ItemCode             string `json:"ItemCode"`
	ItemName             string `json:"ItemName"`
	BarCode              string `json:"BarCode"`
	ItemsGroupCode       int    `json:"ItemsGroupCode"`
	SalesVATGroup        string `json:"SalesVATGroup"`
	ManageSerialNumbers  string `json:"ManageSerialNumbers"`
	ManageBatchNumbers   string `json:"ManageBatchNumbers"`
	ItemPrices           []struct {
		PriceList int     `json:"PriceList"`
		Price     float64 `json:"Price"`
	} `json:"ItemPrices"`
	ItemWarehouseInfoCollection []struct {
		WarehouseCode string  `json:"WarehouseCode"`
		InStock       float64 `json:"InStock"`
	} `json:"ItemWarehouseInfoCollection"`
}

type PartnerDTO struct {
	CardCode     string  `json:"CardCode"`
	CardName     string  `json:"CardName"`
	FederalTaxID string  `json:"FederalTaxID"`
	EmailAddress string  `json:"EmailAddress"`
	Phone1       string  `json:"Phone1"`
	Address      string  `json:"Address"`
	CreditLimit  float64 `json:"CreditLimit"`
	CurrentAccountBalance float64 `json:"CurrentAccountBalance"`
	CardType     string  `json:"CardType"`
	Valid        string  `json:"Valid"`
}

type odataList struct {
	Value json.RawMessage `json:"value"`
}

func (c *Client) SyncItems(db *sql.DB) (int, error) {
	wh := c.Warehouse()
	q := url.Values{}
	q.Set("$select", "ItemCode,ItemName,BarCode,ItemsGroupCode,SalesVATGroup,ManageSerialNumbers,ManageBatchNumbers,ItemPrices,ItemWarehouseInfoCollection")
	q.Set("$filter", "SalesItem eq 'tYES' and ManageSerialNumbers eq 'tNO' and ManageBatchNumbers eq 'tNO'")
	q.Set("$top", "300")
	path := "/Items?" + q.Encode()
	data, _, err := c.Do("GET", path, nil)
	if err != nil {
		// fallback sin filter (algunos SL rechazan el filtro)
		q2 := url.Values{}
		q2.Set("$select", "ItemCode,ItemName,BarCode,ManageSerialNumbers,ManageBatchNumbers,ItemPrices,ItemWarehouseInfoCollection")
		q2.Set("$top", "300")
		data, _, err = c.Do("GET", "/Items?"+q2.Encode(), nil)
		if err != nil {
			return 0, err
		}
	}
	var wrap odataList
	if err := json.Unmarshal(data, &wrap); err != nil {
		return 0, err
	}
	var items []ItemDTO
	if err := json.Unmarshal(wrap.Value, &items); err != nil {
		// a veces responde array directo
		if err2 := json.Unmarshal(data, &items); err2 != nil {
			return 0, err
		}
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	count := 0
	for _, it := range items {
		if isSerialOrBatch(it.ManageSerialNumbers, it.ManageBatchNumbers) {
			// Ocultar del POS (si ya existía de un sync anterior)
			_, _ = tx.Exec(`UPDATE products SET active=0 WHERE sku=?`, it.ItemCode)
			continue
		}
		price := 0.0
		for _, p := range it.ItemPrices {
			if p.PriceList == 1 || price == 0 {
				price = p.Price
			}
		}
		taxRate := 19.0 // IVA Chile (alineado con SAP B1 SBOWI)
		err = database.UpsertProduct(tx, it.ItemCode, nullStr(it.BarCode), it.ItemName, price, taxRate)
		if err != nil {
			return count, err
		}

		var productID int
		if err := tx.QueryRow(`SELECT id FROM products WHERE sku=?`, it.ItemCode).Scan(&productID); err != nil {
			continue
		}
		stock := 0.0
		for _, w := range it.ItemWarehouseInfoCollection {
			if w.WarehouseCode == wh {
				stock = w.InStock
				break
			}
		}
		if stock == 0 && len(it.ItemWarehouseInfoCollection) > 0 {
			stock = it.ItemWarehouseInfoCollection[0].InStock
		}
		var whID int
		_ = tx.QueryRow(`SELECT id FROM warehouses WHERE sap_whs_code=? OR code=? LIMIT 1`, wh, wh).Scan(&whID)
		if whID == 0 {
			whID = 1
		}
		err = database.UpsertInventory(tx, whID, productID, stock, "set")
		if err != nil {
			return count, err
		}
		count++
	}
	if err := tx.Commit(); err != nil {
		return count, err
	}
	// Ocultar demo local y artículos con serie/lote (no aptos para POS)
	_, _ = db.Exec(`UPDATE products SET active=0 WHERE sku LIKE 'P-%'`)
	_, _ = db.Exec(`UPDATE products SET active=0 WHERE sku IN ('A00006')`)
	// Por si el filtro OData falló o quedó basura de syncs previos
	_ = c.deactivateSerialBatchProducts(db)
	c.MarkSynced()
	return count, nil
}

func isSerialOrBatch(serial, batch string) bool {
	return serial == "tYES" || batch == "tYES"
}

// deactivateSerialBatchProducts consulta SAP y desactiva en POS todo ítem con serie/lote.
func (c *Client) deactivateSerialBatchProducts(db *sql.DB) error {
	q := url.Values{}
	q.Set("$select", "ItemCode,ManageSerialNumbers,ManageBatchNumbers")
	q.Set("$filter", "ManageSerialNumbers eq 'tYES' or ManageBatchNumbers eq 'tYES'")
	q.Set("$top", "500")
	data, _, err := c.Do("GET", "/Items?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	var wrap odataList
	if err := json.Unmarshal(data, &wrap); err != nil {
		return err
	}
	var items []ItemDTO
	if wrap.Value != nil {
		_ = json.Unmarshal(wrap.Value, &items)
	} else {
		_ = json.Unmarshal(data, &items)
	}
	for _, it := range items {
		_, _ = db.Exec(`UPDATE products SET active=0 WHERE sku=?`, it.ItemCode)
	}
	return nil
}

func (c *Client) SyncCustomers(db *sql.DB) (int, error) {
	q := url.Values{}
	q.Set("$select", "CardCode,CardName,FederalTaxID,EmailAddress,Phone1,Address,CreditLimit,CurrentAccountBalance,CardType,Valid")
	q.Set("$filter", "CardType eq 'cCustomer'")
	q.Set("$top", "300")
	path := "/BusinessPartners?" + q.Encode()
	data, _, err := c.Do("GET", path, nil)
	if err != nil {
		return 0, err
	}
	var wrap odataList
	_ = json.Unmarshal(data, &wrap)
	var list []PartnerDTO
	if wrap.Value != nil {
		_ = json.Unmarshal(wrap.Value, &list)
	} else {
		_ = json.Unmarshal(data, &list)
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	count := 0
	for _, bp := range list {
		if bp.Valid == "tNO" {
			continue
		}
		err = database.UpsertCustomer(tx, bp.CardCode, bp.CardName, bp.FederalTaxID, bp.EmailAddress, bp.Phone1, bp.Address, bp.CreditLimit, bp.CurrentAccountBalance)
		if err != nil {
			return count, err
		}
		count++
	}
	if err := tx.Commit(); err != nil {
		return count, err
	}
	// Ocultar clientes demo locales no válidos en B1
	_, _ = db.Exec(`UPDATE customers SET active=0 WHERE card_code IN ('C0001','C0002','C0003','C0004')`)
	c.MarkSynced()
	return count, nil
}

func (c *Client) TestConnection() (string, error) {
	if err := c.Login(); err != nil {
		return "", err
	}
	data, _, err := c.Do("GET", "/CompanyService_GetCompanyInfo", nil)
	if err != nil {
		// fallback simple
		_, _, err2 := c.Do("GET", "/Items?$top=1", nil)
		if err2 != nil {
			return "", err
		}
		return "Conexión OK (Items accesible)", nil
	}
	var info map[string]interface{}
	_ = json.Unmarshal(data, &info)
	name, _ := info["CompanyName"].(string)
	if name == "" {
		name = "Company DB conectada"
	}
	return fmt.Sprintf("Conectado a: %s", name), nil
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
