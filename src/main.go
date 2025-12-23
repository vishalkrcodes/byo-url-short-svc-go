package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func checkConnection() string {
	err := db.Ping()
	if err != nil {
		log.Fatal(err)
		return "connection fail"
	}
	return "connection success"
}

func pingConnectionHandler(w http.ResponseWriter, r *http.Request) {
	output := checkConnection()
	fmt.Fprint(w, output)
}

func populateTable() {
	CreateSqliteTable(db)
	PopulateSqliteTable(db, GenerateIDs(10))
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi %s", r.URL.Path[1:])
}

func main() {
	log.Println("Create db connection")
	var err error
	db, err = CreateSqliteConnection()
	if err != nil {
		log.Fatal(err)
	}

	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			log.Fatal("DB connection not closed")
		}
	}(db)
	log.Println("Populate table")
	populateTable()
	http.HandleFunc("/pingdb", pingConnectionHandler)
	http.HandleFunc("/", handler)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
