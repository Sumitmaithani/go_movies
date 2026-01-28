package main

import (
	db "github.com/Sumitmaithani/go-crud-api/db"
	router "github.com/Sumitmaithani/go-crud-api/router"
)

func main() {
	db.InitPostgresDB()
	router.InitRouter().Run()
}
