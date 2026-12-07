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
)

func main() {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	b, _ := json.Marshal(map[string]string{"CompanyDB": "SBOWI", "UserName": "manager", "Password": "manager"})
	resp, _ := client.Post("https://SAPSERVER:50000/b1s/v1/Login", "application/json", bytes.NewReader(b))
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	get := func(path string) {
		r, _ := client.Get("https://SAPSERVER:50000/b1s/v1/" + path)
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println("---", path, r.StatusCode)
		fmt.Println(clip(body, 900))
	}

	get("Invoices(290)?$select=DocEntry,CardCode,DocTotal,DocCurrency&$expand=DocumentLines")
	q := url.Values{}
	q.Set("$select", "Code,Name,Category,VatGroups_Lines")
	q.Set("$top", "20")
	get("VatGroups?" + q.Encode())

	q2 := url.Values{}
	q2.Set("$select", "ItemCode,ItemName,SalesVATGroup")
	q2.Set("$top", "10")
	get("Items?" + q2.Encode())
}

func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
