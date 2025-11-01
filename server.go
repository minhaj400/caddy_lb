package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type Resp struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Hostname string `json:"hostname"`
	TimeUTC  string `json:"time_utc"`
}

func main() {
	name := os.Getenv("NAME")
	if name == "" {
		name = "server"
	}
	version := os.Getenv("VERSION")
	if version == "" {
		version = "v0"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	hostname, _ := os.Hostname()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := Resp{
			Name:     name,
			Version:  version,
			Hostname: hostname,
			TimeUTC:  time.Now().UTC().Format(time.RFC3339),
		}
		b, err := json.MarshalIndent(resp, "", " ")
		if err != nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, string(b))
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("starting %s (%s) on %s\n", name, version, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
