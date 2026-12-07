package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	client := &http.Client{Transport: tr}
	dbs := []string{"SBOWI", "BELCAM", "SBODEMOPU", "SBODEMOUS", "SBODEMOCL"}
	for _, db := range dbs {
		body, _ := json.Marshal(map[string]string{
			"CompanyDB": db,
			"UserName":  "manager",
			"Password":  "manager",
		})
		req, _ := http.NewRequest("POST", "https://SAPSERVER:50000/b1s/v1/Login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println(db, "ERR", err)
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%s => %d %s\n", db, resp.StatusCode, string(data))
	}
}
