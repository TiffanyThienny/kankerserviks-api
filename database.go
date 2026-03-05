package main

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDatabase() {

	dsn := "root:@tcp(127.0.0.1:3306)/kankerserviks"

	db, err := sql.Open("mysql", dsn)

	if err != nil {
		log.Fatal(err)
	}

	DB = db

	err = DB.Ping()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected")
}