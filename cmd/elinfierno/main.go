package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"barelinfierno.es/internal/newsite"
)

func main() {
	path := os.Getenv("DATABASE_PATH")
	if path == "" {
		path = "data/elinfierno.db"
	}
	app, err := newsite.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "create-admin" {
			log.Fatal("usage: elinfierno create-admin USERNAME")
		}
		if err := app.CreateAdmin(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Administrator ready")
		return
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8090"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("El Infierno local site listening on http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
