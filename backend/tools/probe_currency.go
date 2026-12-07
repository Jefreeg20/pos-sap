package main

import (
  "bytes"
  "crypto/tls"
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/http/cookiejar"
)

func main() {
  jar, _ := cookiejar.New(nil)
  client := &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
  body, _ := json.Marshal(map[string]string{"CompanyDB":"SBOWI","UserName":"manager","Password":"manager"})
  resp, err := client.Post("https://SAPSERVER:50000/b1s/v1/Login", "application/json", bytes.NewReader(body))
  if err != nil { panic(err) }
  io.ReadAll(resp.Body); resp.Body.Close()

  get := func(path string) {
    r, err := client.Get("https://SAPSERVER:50000/b1s/v1"+path)
    if err != nil { fmt.Println(path, err); return }
    defer r.Body.Close()
    b, _ := io.ReadAll(r.Body)
    fmt.Println(path, r.StatusCode, string(b)[:min(500,len(b))])
  }
  get("/CompanyService_GetAdminInfo")
  // try currency
  req,_ := http.NewRequest("POST","https://SAPSERVER:50000/b1s/v1/CompanyService_GetCompanyInfo", bytes.NewReader([]byte("{}")))
  req.Header.Set("Content-Type","application/json")
  r,_ := client.Do(req)
  b,_ := io.ReadAll(r.Body); r.Body.Close(); fmt.Println("CompanyInfo", r.StatusCode, string(b)[:min(800,len(b))])

  get("/BusinessPartners('C50000')?$select=CardCode,CardName,Currency,CardType")
  get("/Items('C00013')?$select=ItemCode,ItemName,SalesUnit,InventoryUOM")
  get("/SBOBobService_GetCurrencyRate")
}
func min(a,b int) int { if a<b {return a}; return b }
