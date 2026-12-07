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
	q.Set("$select", "ItemCode,ItemName,ManageSerialNumbers,ManageBatchNumbers,SalesItem,InventoryItem")
	q.Set("$filter", "SalesItem eq 'tYES' and ManageSerialNumbers eq 'tNO' and ManageBatchNumbers eq 'tNO'")
	q.Set("$top", "20")
	r, _ := client.Get("https://SAPSERVER:50000/b1s/v1/Items?" + q.Encode())
	body, _ := io.ReadAll(r.Body)
	r.Body.Close()
	fmt.Println(r.StatusCode, string(body)[:min(len(body), 1500)])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
