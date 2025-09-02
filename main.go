package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", requestHandler)

	port := ":3000"
	log.Printf("Starting server on port %s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Логика обработки входящего запроса
func requestHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request: Method=%s, URL=%s, RemoteAddr=%s\n", r.Method, r.URL.Path, r.RemoteAddr)

	fmt.Println(w, "Request received: %s %s\n", r.Method, r.URL.Path)
}

// Если я хочу написать телеграм чат, то мне нужно:
//- Модуль общения с тележным API
//- Модуль обработки пользовательских запросов
// Main модуль - запускатор/объединитель
