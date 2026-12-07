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
	try := func(item string) {
		inv := map[string]interface{}{
			"CardCode": "C20000", "DocDate": today, "DocDueDate": today,
			"DocumentLines": []map[string]interface{}{
				{"ItemCode": item, "Quantity": 1, "UnitPrice": 25, "WarehouseCode": "01"},
			},
		}
		bb, _ := json.Marshal(inv)
		r, _ := client.Post("https://SAPSERVER:50000/b1s/v1/Invoices", "application/json", bytes.NewReader(bb))
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println(item, r.StatusCode, string(body)[:min(280, len(body))])
	}
	try("P-4002")
	try("A00001")
	try("")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
