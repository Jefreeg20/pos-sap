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
	resp, _ := client.Post("https://SAPSERVER:50000/b1s/v1/Login", "application/json", bytes.NewReader(b))
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	today := time.Now().Format("2006-01-02")
	inv := map[string]interface{}{
		"CardCode": "C000001",
		"DocDate":  today,
		"DocDueDate": today,
		"Comments": "POS test CLP",
		"DocumentLines": []map[string]interface{}{
			{"ItemCode": "A00001", "Quantity": 1, "UnitPrice": 1000, "WarehouseCode": "01"},
		},
	}
	bb, _ := json.Marshal(inv)
	r, err := client.Post("https://SAPSERVER:50000/b1s/v1/Invoices", "application/json", bytes.NewReader(bb))
	if err != nil {
		panic(err)
	}
	ibody, _ := io.ReadAll(r.Body)
	r.Body.Close()
	fmt.Println("INV", r.StatusCode, clip(ibody, 400))
	var posted map[string]interface{}
	_ = json.Unmarshal(ibody, &posted)
	entry, _ := posted["DocEntry"].(float64)
	total, _ := posted["DocTotal"].(float64)
	if entry == 0 {
		return
	}
	fmt.Println("DocEntry", entry, "DocTotal", total)

	pay := map[string]interface{}{
		"CardCode":    "C000001",
		"DocDate":     today,
		"CashSum":     total,
		"CashAccount": "1-1-010-10-001",
		"DocCurrency": "CLP",
		"PaymentInvoices": []map[string]interface{}{
			{"DocEntry": int(entry), "SumApplied": total, "InvoiceType": "it_Invoice"},
		},
	}
	pb, _ := json.Marshal(pay)
	pr, err := client.Post("https://SAPSERVER:50000/b1s/v1/IncomingPayments", "application/json", bytes.NewReader(pb))
	if err != nil {
		panic(err)
	}
	pbody, _ := io.ReadAll(pr.Body)
	pr.Body.Close()
	fmt.Println("PAY", pr.StatusCode, clip(pbody, 500))
}

func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
