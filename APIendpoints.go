package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

//API Handlers
func proxyRequest(w http.ResponseWriter, targetURL string) {
	resp, err := http.Get(targetURL)
	if err != nil {
		http.Error(w, fmt.Sprintf("API request failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	_, err = io.Copy(w, resp.Body)
	if err != nil {
		log.Printf("Error copying response: %v", err)
	}
}

func getAllModels(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/models")
}

func getModelByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/models/")
	proxyRequest(w, "http://localhost:3000/api/models/"+id)
}

func getAllCategories(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/categories")
}

func getAllManufacturers(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/manufacturers")
}
