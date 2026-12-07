package sapb1

import (
	"encoding/json"
	"fmt"
	"time"
)

func (c *Client) LocalCurrency() string {
	data, code, err := c.Do("POST", "/CompanyService_GetAdminInfo", map[string]interface{}{})
	if err != nil || code >= 300 {
		return ""
	}
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	if v, ok := m["LocalCurrency"].(string); ok {
		return v
	}
	return ""
}

func (c *Client) PartnerCurrency(cardCode string) string {
	data, code, err := c.Do("GET", "/BusinessPartners('"+cardCode+"')?$select=CardCode,Currency", nil)
	if err != nil || code >= 300 {
		return ""
	}
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	if v, ok := m["Currency"].(string); ok {
		return v
	}
	return ""
}

// EnsureCurrencyRate fija tipo de cambio del día para monedas distintas a la local.
func (c *Client) EnsureCurrencyRate(currency string, rate float64, on time.Time) error {
	if currency == "" || currency == "##" {
		return nil
	}
	local := c.LocalCurrency()
	if local != "" && currency == local {
		return nil
	}
	if rate <= 0 {
		rate = 1
	}
	payload := map[string]interface{}{
		"Currency": currency,
		"Rate":     fmt.Sprintf("%.6f", rate),
		"RateDate": on.Format("2006-01-02"),
	}
	_, code, err := c.Do("POST", "/SBOBobService_SetCurrencyRate", payload)
	// 204 No Content = OK
	if err != nil && code != 204 {
		return err
	}
	return nil
}

func (c *Client) EnsurePartnerRate(cardCode string, on time.Time) {
	cur := c.PartnerCurrency(cardCode)
	if cur == "" || cur == "##" {
		return
	}
	_ = c.EnsureCurrencyRate(cur, 1, on)
	// también EUR/USD comunes en demos
	_ = c.EnsureCurrencyRate("EUR", 1, on)
	_ = c.EnsureCurrencyRate("USD", 1, on)
}
