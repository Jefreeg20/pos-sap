package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"time"
)

func main() {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	b, _ := json.Marshal(map[string]string{"CompanyDB": "SBOWI", "UserName": "manager", "Password": "manager"})
	resp, _ := client.Post("https://SAPSERVER:50000/b1s/v1/Login", "application/json", bytes.NewReader(b))
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	get := func(path string) string {
		r, _ := client.Get("https://SAPSERVER:50000/b1s/v1/" + path)
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println("---", path, r.StatusCode)
		fmt.Println(clip(body, 700))
		return string(body)
	}

	get("Invoices(290)")
	q := url.Values{}
	q.Set("$select", "CardCode,CardName,Currency,VatLiable,FederalTaxID,CardForeignName")
	q.Set("$filter", "CardCode eq 'C000001' or CardCode eq 'C20000' or CardCode eq 'C50000' or CardCode eq 'C23900'")
	get("BusinessPartners?" + q.Encode())

	today := time.Now().Format("2006-01-02")
	tryInv := func(card, item string, price float64, extra map[string]interface{}) {
		line := map[string]interface{}{"ItemCode": item, "Quantity": 1, "UnitPrice": price, "WarehouseCode": "01"}
		for k, v := range extra {
			line[k] = v
		}
		inv := map[string]interface{}{
			"CardCode": card, "DocDate": today, "DocDueDate": today, "Comments": "POS probe",
			"DocumentLines": []map[string]interface{}{line},
		}
		bb, _ := json.Marshal(inv)
		r, _ := client.Post("https://SAPSERVER:50000/b1s/v1/Invoices", "application/json", bytes.NewReader(bb))
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println("INV", card, r.StatusCode, clip(body, 280))
		if r.StatusCode >= 300 {
			return
		}
		var posted map[string]interface{}
		_ = json.Unmarshal(body, &posted)
		entry := int(posted["DocEntry"].(float64))
		total := posted["DocTotal"].(float64)
		cur, _ := posted["DocCurrency"].(string)
		pay := map[string]interface{}{
			"CardCode": card, "DocDate": today, "CashSum": total, "CashAccount": "1-1-010-10-001",
			"PaymentInvoices": []map[string]interface{}{
				{"DocEntry": entry, "SumApplied": total, "InvoiceType": "it_Invoice"},
			},
		}
		if cur != "" {
			pay["DocCurrency"] = cur
		}
		// if EUR fail expected; for CLP/## should work
		if cur == "EUR" {
			fmt.Println("skip pay EUR")
			return
		}
		pb, _ := json.Marshal(pay)
		pr, _ := client.Post("https://SAPSERVER:50000/b1s/v1/IncomingPayments", "application/json", bytes.NewReader(pb))
		pbody, _ := io.ReadAll(pr.Body)
		pr.Body.Close()
		fmt.Println("PAY", card, cur, pr.StatusCode, clip(pbody, 350))
	}

	tryInv("C20000", "A00001", 1000, nil)
	tryInv("C23900", "A00001", 1000, nil)
	tryInv("C000001", "A00001", 1000, map[string]interface{}{"TaxCode": "IVA"})
	tryInv("C000001", "A00001", 1000, map[string]interface{}{"VatGroup": "IVA"})
	tryInv("C000001", "A00001", 1000, map[string]interface{}{"VatGroup": "V0"})
}

func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
