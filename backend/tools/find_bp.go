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
			fmt.Println(err)
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Println("---", path, r.StatusCode)
		fmt.Println(clip(body, 1500))
	}

	q := url.Values{}
	q.Set("$select", "CardCode,CardName,Currency,CardType")
	q.Set("$filter", "CardType eq 'cCustomer'")
	q.Set("$top", "25")
	get("BusinessPartners?" + q.Encode())

	q2 := url.Values{}
	q2.Set("$select", "Code,Name,AcctCurrency")
	q2.Set("$filter", "Code eq '1-1-010-10-001'")
	get("ChartOfAccounts?" + q2.Encode())

	q3 := url.Values{}
	q3.Set("$select", "Code,Name,AcctCurrency")
	q3.Set("$filter", "AcctCurrency eq '##'")
	q3.Set("$top", "15")
	get("ChartOfAccounts?" + q3.Encode())

	get("Invoices(290)?$select=DocEntry,DocNum,CardCode,DocCurrency,DocTotal,DocTotalFc,PaidToDate,DocumentStatus")
}

func clip(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
