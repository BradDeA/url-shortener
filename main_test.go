package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHash(t *testing.T) {
	input := 10
	got := Hash(10)
	want := 10
	if len(got) != input {
		t.Errorf("got %v, want %v", len(got), want)
	}
}

func TestShortenHandler(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(string(schema))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/shorten", strings.NewReader(`{"url": "https://boot.dev"}`))
	rr := httptest.NewRecorder()
	shortenHandler(db).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("shorten failed")
	}
}

func TestRedirectHandler(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(string(schema))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO shortened_urls (base, hash) VALUES (?, ?)", "https://boot.dev", "abc123")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/abc123", strings.NewReader(`{"url": "https://boot.dev"}`))
	req.SetPathValue("hash", "abc123")
	rr := httptest.NewRecorder()
	redirectHandler(db).ServeHTTP(rr, req)
	if rr.Code != http.StatusFound || rr.Header().Get("Location") != "https://boot.dev" {
		t.Errorf("redirect failed")
	}
}
