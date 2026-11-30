package main

import (
	"embed"
	"io/fs"

	"encoding/json"
	"log"
	"net/http"

	"os"

	"strings"
	"sync"
	"time"
)

type Link struct {
	URL     string         `json:"url"`
	Clicks  int            `json:"clicks"`
	Daily   map[string]int `json:"daily,omitempty"`
	Created string         `json:"created,omitempty"`
}
type Store struct {
	mu    sync.Mutex
	Links map[string]Link
	Path  string
}

func (s *Store) save() error {
	b, e := json.Marshal(s.Links)
	if e != nil {
		return e
	}
	if e = os.WriteFile(s.Path+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(s.Path+".tmp", s.Path)
}
func (s *Store) handler() http.Handler {
	m := http.NewServeMux()
	assets, err := fs.Sub(webAssets, "static")
	if err != nil {
		panic(err)
	}
	m.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))
	m.HandleFunc("POST /api/links", s.createLink)
	m.HandleFunc("GET /api/links", s.listLinks)
	m.HandleFunc("DELETE /api/links/{id}", s.deleteLink)
	m.HandleFunc("GET /api/links/{id}", s.getLink)
	m.HandleFunc("GET /r/{id}", s.redirectLink)
	m.HandleFunc("GET /", s.dashboard)
	return m
}
func main() {
	p := os.Getenv("DATA_FILE")
	if p == "" {
		p = "links.json"
	}
	s := &Store{Links: map[string]Link{}, Path: p}
	if b, e := os.ReadFile(p); e == nil {
		if e = json.Unmarshal(b, &s.Links); e != nil || s.Links == nil {
			log.Fatal("Invalid data file")
		}
	} else if !os.IsNotExist(e) {
		log.Fatal(e)
	}
	addr := os.Getenv("ADDR")
	if strings.TrimSpace(addr) == "" {
		addr = "127.0.0.1:8080"
	}
	log.Fatal((&http.Server{Addr: addr, Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}).ListenAndServe())
}

//go:embed index.html
var page string

//go:embed static
var webAssets embed.FS
