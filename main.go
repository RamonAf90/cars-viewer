package main

import (
	//"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Car struct {
	ID             int               `json:"id"`
	Name           string            `json:"name"`
	ManufacturerID int               `json:"manufacturerId"`
	Year           int               `json:"year"`
	Image          string            `json:"image"`
	Specifications map[string]string `json:"specifications"`
}

func main() {
	// 1. Start API server
	startAPIServer()

	// 2. Setup routes
	http.Handle("/", http.FileServer(http.Dir("./frontend")))
	http.Handle("/images/", http.StripPrefix("/images/",
		http.FileServer(http.Dir(filepath.Join("api", "img")))))

	// 3. API endpoints
	http.HandleFunc("/api/models", getAllModels)
	http.HandleFunc("/api/models/", getModelByID)
	
	// 4. Frontend routes
	http.HandleFunc("/cars", serveCarsPage)
	http.HandleFunc("/car/", serveCarPage)

	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func startAPIServer() {
	cmd := exec.Command("make", "run")
	cmd.Dir = "./api"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
	log.Println("API server running on port 3000")

	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("API server exited: %v", err)
		}
	}()
}

func getAllModels(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/models")
}

func getModelByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/models/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/models/%s", id))
}

func serveCarsPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "index.html"))
}

func serveCarPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "car.html"))
}

func proxyRequest(w http.ResponseWriter, targetURL string) {
	resp, err := http.Get(targetURL)
	if err != nil {
		http.Error(w, fmt.Sprintf("API connection error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	io.Copy(w, resp.Body)
}