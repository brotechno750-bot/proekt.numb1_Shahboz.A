package main

import (
	"database/sql"
	"io/ioutil"
)

func initDB(db *sql.DB) error {
	b, err := ioutil.ReadFile("migrations/init.sql")
	if err != nil {
		return err
	}
	_, err = db.Exec(string(b))
	return err
}
