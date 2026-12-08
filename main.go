package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"

	_ "modernc.org/sqlite"
)

type request struct {
	URL string `json:"url"`
}

type response struct {
	ShortURL string `json:"short_url"`
}

func main() {
	mux := http.NewServeMux()

	db, err := sql.Open("sqlite", "./urls.db")
	if err != nil {
		fmt.Println("Database failed to initalize")
		os.Exit(1)
	}
	defer db.Close()

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(string(schema))
	if err != nil {
		log.Fatal(err)
	}

	mux.HandleFunc("POST /shorten", shortenHandler(db))

	http.ListenAndServe(":8080", mux)
}

func Hash(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range length {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

func shortenHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Decode JSON from r.Body into shortenRequest
		req := request{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// 2. Generate a hash with Hash(6)
		hash := Hash(10)
		// 3. Insert into shortened_urls with db.Exec
		_, err = db.Exec("INSERT INTO shortened_urls (base, hash) VALUES (?, ?)", req.URL, hash)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// 4. Write JSON response with shortenResponse
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{ShortURL: "http://localhost:8080/" + hash})
	}
}
