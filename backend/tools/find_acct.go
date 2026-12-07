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
		r, err := client.Get("https://SAPSERVER:50000/b1s/v1/" + path)
		if err != nil {
			fmt.Println(path, err)
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println("---", path, r.StatusCode)
		fmt.Println(clip(body, 1200))
	}

	q := url.Values{}
	q.Set("$select", "Code,Name,AcctCurrency,CashBox")
	q.Set("$filter", "CashBox eq 'tYES'")
	q.Set("$top", "30")
	get("ChartOfAccounts?" + q.Encode())

	q2 := url.Values{}
	q2.Set("$select", "Code,Name,AcctCurrency")
	q2.Set("$filter", "AcctCurrency eq 'EUR'")
	q2.Set("$top", "20")
	get("ChartOfAccounts?" + q2.Encode())

	get("PaymentMethods?$top=10")
	get("BusinessPartners('C50000')?$select=CardCode,CardName,Currency,CashAccount,DebitorAccount")
}

func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
