package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

func main() {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	login := map[string]string{"CompanyDB": "SBOWI", "UserName": "manager", "Password": "manager"}
	b, _ := json.Marshal(login)
	resp, err := client.Post("https://SAPSERVER:50000/b1s/v1/Login", "application/json", bytes.NewReader(b))
	must(err)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	// Admin info local currency
	req, _ := http.NewRequest("POST", "https://SAPSERVER:50000/b1s/v1/CompanyService_GetAdminInfo", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	must(err)
	admin, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("AdminInfo", resp.StatusCode, clip(admin, 900))

	var adminMap map[string]interface{}
	_ = json.Unmarshal(admin, &adminMap)
	local, _ := adminMap["LocalCurrency"].(string)
	sys, _ := adminMap["SystemCurrency"].(string)
	fmt.Println("LocalCurrency=", local, "SystemCurrency=", sys)

	today := time.Now().Format("2006-01-02")
	// Set EUR rate if needed
	rateBody, _ := json.Marshal(map[string]interface{}{
		"Currency": "EUR",
		"Rate":     "1.0",
		"RateDate": today,
	})
	req, _ = http.NewRequest("POST", "https://SAPSERVER:50000/b1s/v1/SBOBobService_SetCurrencyRate", bytes.NewReader(rateBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	must(err)
	rb, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("SetCurrencyRate", resp.StatusCode, string(rb))

	// Try invoice with EUR customer
	inv := map[string]interface{}{
		"CardCode":   "C50000",
		"DocDate":    today,
		"DocDueDate": today,
		"Comments":   "POS test invoice",
		"DocumentLines": []map[string]interface{}{
			{"ItemCode": "C00013", "Quantity": 1, "UnitPrice": 100, "WarehouseCode": "01"},
		},
	}
	ib, _ := json.Marshal(inv)
	resp, err = client.Post("https://SAPSERVER:50000/b1s/v1/Invoices", "application/json", bytes.NewReader(ib))
	must(err)
	ibody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("Invoice1", resp.StatusCode, clip(ibody, 500))

	if resp.StatusCode >= 300 {
		// try with DocCurrency local
		if local == "" {
			local = "USD"
		}
		inv["DocCurrency"] = local
		ib, _ = json.Marshal(inv)
		resp, err = client.Post("https://SAPSERVER:50000/b1s/v1/Invoices", "application/json", bytes.NewReader(ib))
		must(err)
		ibody, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Println("Invoice2 DocCurrency", local, resp.StatusCode, clip(ibody, 500))
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
