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

	q := url.Values{}
	q.Set("$select", "Code,Name,AcctCurrency")
	q.Set("$filter", "substringof('Caja', Name)")
	q.Set("$top", "40")
	r, _ := client.Get("https://SAPSERVER:50000/b1s/v1/ChartOfAccounts?" + q.Encode())
	body, _ := io.ReadAll(r.Body)
	r.Body.Close()
	fmt.Println(r.StatusCode, string(body))

	// also try contains
	q2 := url.Values{}
	q2.Set("$select", "Code,Name,AcctCurrency")
	q2.Set("$filter", "startswith(Code,'1-1-010')")
	q2.Set("$top", "40")
	r2, _ := client.Get("https://SAPSERVER:50000/b1s/v1/ChartOfAccounts?" + q2.Encode())
	body2, _ := io.ReadAll(r2.Body)
	r2.Body.Close()
	fmt.Println("---", r2.StatusCode)
	fmt.Println(string(body2))
}
