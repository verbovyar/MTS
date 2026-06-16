package main

import (
	"log"
	"net/http"

	"github.com/student/ogen-task-api/internal/oas"
	"github.com/student/ogen-task-api/internal/service"
)

func main() {
	server, err := oas.NewServer(service.New())
	if err != nil {
		log.Fatal(err)
	}

	log.Println("server started on http://localhost:8080")
	if err := http.ListenAndServe(":8080", server); err != nil {
		log.Fatal(err)
	}
}
