# Url Shortener

A lightweight & fast URL shortener built with Go & SQLite

## Features

- shortens URLs
- validates input
- redirects with short hashes
- persistent data in SQLite

## Installation Guide

go version 1.22 or later is required to run this program

- Clone the repository

```sh
git clone https://github.com/BradDeA/url-shortener.git
```

- Navigate to the directory

```sh
cd url-shortener
```

- Start the server

```sh
go run .
```

You can then submit requests to the shortener tool using `curl`

```sh
curl -X POST http://localhost:8080/shorten -H "Content-Type: application/json" -d '{"url": "https://example.com"}'
```

### All requests must use `http` or `https`

## Testing

To run the test files use

```sh
go test -v
```
