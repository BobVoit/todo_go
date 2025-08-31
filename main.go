package main

import (
	"todoapi/internal/routes"
	"todoapi/internal/storage"
)

func main() {
	storage.InitDB()
	r := routes.SetupRouter()
	r.Run()
}
