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
	b, _ := json.Marshal(map[string]string{"CompanyDB": "SBOWI", "UserName": "manager", "Password": "manager"})
	resp, _ := client.Post("https://SAPSERVER:50000/b1s/v1/Login", "application/json", bytes.NewReader(b))
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	today := time.Now().Format("2006-01-02")
	_, _, _ = today, client, post

	try := func(name string, payload map[string]interface{}) {
		bb, _ := json.Marshal(payload)
		r, err := client.Post("https://SAPSERVER:50000/b1s/v1/IncomingPayments", "application/json", bytes.NewReader(bb))
		if err != nil {
			fmt.Println(name, err)
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println(name, r.StatusCode, clip(body, 350))
	}

	baseInv := 290
	amount := 100.0

	try("A cash no account EUR", map[string]interface{}{
		"CardCode": "C50000", "DocDate": today, "CashSum": amount, "DocCurrency": "EUR",
		"PaymentInvoices": []map[string]interface{}{{"DocEntry": baseInv, "SumApplied": amount, "InvoiceType": "it_Invoice"}},
	})
	try("B cash no account CLP", map[string]interface{}{
		"CardCode": "C50000", "DocDate": today, "CashSum": amount, "DocCurrency": "CLP",
		"PaymentInvoices": []map[string]interface{}{{"DocEntry": baseInv, "SumApplied": amount, "InvoiceType": "it_Invoice"}},
	})
	try("C cash only", map[string]interface{}{
		"CardCode": "C50000", "DocDate": today, "CashSum": amount,
		"PaymentInvoices": []map[string]interface{}{{"DocEntry": baseInv, "SumApplied": amount, "InvoiceType": "it_Invoice"}},
	})
}

func post() {}
func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
