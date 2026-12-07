package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

func main() {
	path := `..\pos_sap.db`
	if _, err := os.Stat(path); err != nil {
		path = `pos_sap.db`
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT id, doc_number, IFNULL(sap_doc_entry,0), IFNULL(sap_doc_num,0), IFNULL(sap_sync_status,''), IFNULL(sap_sync_error,'')
		FROM documents ORDER BY id DESC LIMIT 10`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	fmt.Println("=== documents ===")
	for rows.Next() {
		var id, entry, num int
		var numStr, status, errMsg string
		_ = rows.Scan(&id, &numStr, &entry, &num, &status, &errMsg)
		fmt.Printf("id=%d %s entry=%d num=%d status=%s err=%s\n", id, numStr, entry, num, status, errMsg)
	}

	prows, _ := db.Query(`SELECT id, sku, name FROM products WHERE active=1 ORDER BY id LIMIT 30`)
	defer prows.Close()
	fmt.Println("=== products ===")
	for prows.Next() {
		var id int
		var sku, name string
		_ = prows.Scan(&id, &sku, &name)
		fmt.Printf("%d %s %s\n", id, sku, name)
	}

	lrows, _ := db.Query(`SELECT action, ok, IFNULL(message,'') FROM b1_sync_log ORDER BY id DESC LIMIT 12`)
	defer lrows.Close()
	fmt.Println("=== logs ===")
	for lrows.Next() {
		var action, msg string
		var ok int
		_ = lrows.Scan(&action, &ok, &msg)
		fmt.Printf("%s ok=%d %s\n", action, ok, msg)
	}
}
