package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net-http-module/details"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Health check endpoint hit")
	response := map[string]string{
		"status":    "Server up and Running",
		"timestamp": time.Now().String(),
	}
	json.NewEncoder(w).Encode(response)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving the Homepage")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Welcome to the Go Web Server homepage!")
}

func detailshandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Details endpoint hit")

	hostname, err := details.GetHostname()
	if err != nil {
		http.Error(w, "Failed to get hostname", http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, "this is the hostname: ", hostname)

}

func ipHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("IP endpoint hit")
	ip, err := details.GetIp()
	if err != nil {
		http.Error(w, "Failed to get IP address", http.StatusInternalServerError)
		return
	}
	fmt.Println("this is the IP address: ", ip)

	json.NewEncoder(w).Encode(map[string]any{
		"ip": ip.String(),
		"name": details.Details["name"],
		"version": details.Details["version"],
	})
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/books/{title}/page/{page}", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		title := vars["title"]
		page := vars["page"]

		fmt.Fprintf(w, "You've requested the book: %s on page %s\n", title, page)
	})

	r.HandleFunc("/health", healthHandler)
	r.HandleFunc("/", rootHandler)
	r.HandleFunc("/details", detailshandler)
	r.HandleFunc("/ip", ipHandler)
	http.ListenAndServe(":80", r)
}
