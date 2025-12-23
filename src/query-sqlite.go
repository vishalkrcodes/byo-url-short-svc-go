package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func CreateSqliteConnection() (*sql.DB, error) {
	conn, err := sql.Open("sqlite", ":memory:")
	return conn, err
}

const CREATE_TABLE_SQLITE = `CREATE TABLE url_redirect (
	url_ld TEXT PRIMARY KEY,
	url_text TEXT,
	expiry INTEGER 
);
`
const POPULATE_TABLE_SQLITE = `INSERT INTO url_redirect 
	VALUES (?,?,?)
`
const GET_FREE_URL_SQLITE = `SELECT url_id FROM url_redirect
	WHERE expire < now()
	LIMIT 1;
`

const ADD_URL_ENTRY_SQLITE = `UPDATE url_redirect
	SET url_text = ?,expiry=?
	WHERE url_id = ? 
`

func CreateSqliteTable(db *sql.DB) {
	statement, err := db.Prepare(CREATE_TABLE_SQLITE)
	if err != nil {
		log.Fatal(err)
	}
	defer statement.Close()
	_, err = statement.Exec()
	if err != nil {
		log.Fatal(err)
	}
}

func PopulateSqliteTable(db *sql.DB, ids []string) {
	statement, err := db.Prepare(POPULATE_TABLE_SQLITE)
	if err != nil {
		log.Fatal(err)
	}
	defer statement.Close()
	for _, id := range ids {
		_, err := statement.Exec(id, "", 0)
		if err != nil {
			log.Fatal(err)
		}
	}
}
