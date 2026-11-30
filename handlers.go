package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

func (s *Store) createLink(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL   string `json:"url"`
		Alias string `json:"alias"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	u, e := url.Parse(in.URL)
	if e != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		http.Error(w, "Invalid URL", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id := in.Alias
	if id != "" {
		if !regexp.MustCompile(`^[a-zA-Z0-9_-]{3,48}$`).MatchString(id) {
			http.Error(w, "Invalid alias", 400)
			return
		}
		if _, ok := s.Links[id]; ok {
			http.Error(w, "Alias already exists", 409)
			return
		}
	}
	for id == "" {
		b := make([]byte, 8)
		if _, e = rand.Read(b); e != nil {
			http.Error(w, "Unavailable", 500)
			return
		}
		id = hex.EncodeToString(b)
		if _, ok := s.Links[id]; !ok {
			break
		}
		id = ""
	}
	s.Links[id] = Link{URL: u.String(), Created: time.Now().UTC().Format(time.RFC3339)}
	if s.save() != nil {
		delete(s.Links, id)
		http.Error(w, "Storage unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{"id": id, "path": "/r/" + id})
}

func (s *Store) listLinks(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.Links)
}

func (s *Store) deleteLink(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	l, ok := s.Links[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	delete(s.Links, id)
	if s.save() != nil {
		s.Links[id] = l
		http.Error(w, "Storage unavailable", 500)
		return
	}
	w.WriteHeader(204)
}

func (s *Store) getLink(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.Links[r.PathValue("id")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(l)
}

func (s *Store) redirectLink(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	l, ok := s.Links[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == "GET" {
		old := l
		l.Clicks++
		l.Daily = make(map[string]int)
		for k, v := range old.Daily {
			l.Daily[k] = v
		}
		l.Daily[time.Now().UTC().Format("2006-01-02")]++
		s.Links[id] = l
		if s.save() != nil {
			s.Links[id] = old
			http.Error(w, "Storage unavailable", 500)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, l.URL, 302)
}

func (s *Store) dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}
