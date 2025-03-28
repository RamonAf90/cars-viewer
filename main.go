package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// 1. Start API server
	startAPIServer()

	// 2. Configure routes
	http.Handle("/", loggingMiddleware(http.FileServer(http.Dir("./frontend"))))
	http.Handle("/images/", http.StripPrefix("/images/",
		http.FileServer(http.Dir(filepath.Join("api", "img")))))

	// Frontend routes
	http.HandleFunc("/model/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("frontend", "model.html"))
	})

	// API endpoints
	http.HandleFunc("/api/models", handleAllModels)
	http.HandleFunc("/api/models/", handleSingleModel)
	http.HandleFunc("/api/manufacturers", handleAllManufacturers)
	http.HandleFunc("/api/manufacturers/", handleSingleManufacturer)
	http.HandleFunc("/api/categories", handleAllCategories)
	http.HandleFunc("/api/categories/", handleSingleCategory)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Route handlers
func handleAllModels(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/models")
}

func handleSingleModel(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/models/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/models/%s", id))
}

func handleAllManufacturers(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/manufacturers")
}

func handleSingleManufacturer(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/manufacturers/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/manufacturers/%s", id))
}

func handleAllCategories(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/categories")
}

func handleSingleCategory(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/categories/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/categories/%s", id))
}

// Helper functions
func startAPIServer() {
	cmd := exec.Command("make", "run")
	cmd.Dir = "./api"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
	log.Println("API server started on :3000")

	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("API server exited: %v", err)
		}
	}()
}

func proxyRequest(w http.ResponseWriter, targetURL string) {
	resp, err := http.Get(targetURL)
	if err != nil {
		http.Error(w, fmt.Sprintf("Gateway error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeader(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func copyHeader(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("Incoming request: %s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}
