package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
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
	mux.HandleFunc("GET /{hash}", redirectHandler(db))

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
		req := request{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		parsedURL, err := url.ParseRequestURI(req.URL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" || parsedURL.Host == "" {
			http.Error(w, "Invalid URL", http.StatusBadRequest)
			return
		}

		hash := Hash(10)
		_, err = db.Exec("INSERT INTO shortened_urls (base, hash) VALUES (?, ?)", req.URL, hash)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{ShortURL: "http://localhost:8080/" + hash})
	}
}

func redirectHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var baseURL string
		hash := r.PathValue("hash")
		err := db.QueryRow("SELECT base FROM shortened_urls WHERE hash = ?", hash).Scan(&baseURL)
		if err != nil {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}
		http.Redirect(w, r, baseURL, http.StatusFound)

	}
}
