package main

import (
	"log"

	"test/web"
)

func main() {
	store := web.NewStore()
	web.SeedSample(store)

	r := web.NewServer(store)
	log.Println("listening on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
