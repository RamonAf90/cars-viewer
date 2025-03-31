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
	"text/template"
)

type Car struct {
	ID             int               `json:"id"`
	Name           string            `json:"name"`
	ManufacturerID int               `json:"manufacturerId"`
	Year           int               `json:"year"`
	Image          string            `json:"image"`
	Specifications map[string]string `json:"specifications"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

var (
	templates *template.Template
)

func main() {

	//  Initialize templates
	var err error
	templates, err = template.ParseGlob("frontend/*.html")
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	// 1. Start API server
	startAPIServer()

	// 2. Setup routes
	//http.Handle("/", http.FileServer(http.Dir("./frontend")))
	http.Handle("/static/", http.StripPrefix("/static/", 
		http.FileServer(http.Dir("./frontend"))))
	http.Handle("/images/", http.StripPrefix("/images/",
		http.FileServer(http.Dir(filepath.Join("api", "img")))))

	// 3. API endpoints
	http.HandleFunc("/api/models", getAllModels)
	http.HandleFunc("/api/models/", getModelByID)
	http.HandleFunc("/api/categories", getAllCategories)
	http.HandleFunc("/api/categories/", getCategoryByID)
	http.HandleFunc("/api/manufacturers", getAllManufacturers)
	http.HandleFunc("/api/manufacturers/", getManufacturerByID)
	
	
	// 4. Frontend routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/cars", carsHandler)
	http.HandleFunc("/car/", carHandler)
	http.HandleFunc("/categories", categoriesHandler)
	http.HandleFunc("/category/", categoryHandler)
	http.HandleFunc("/manufacturers", manufacturersHandler)
	http.HandleFunc("/manufacturer/", manufacturerHandler)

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
//API Handlers
func getAllModels(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/models")
}

func getModelByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/models/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/models/%s", id))
}

func getAllCategories(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/categories")
}

func getCategoryByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/categories/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/categories/%s", id))
}

func getAllManufacturers(w http.ResponseWriter, r *http.Request) {
	proxyRequest(w, "http://localhost:3000/api/manufacturers")
}

func getManufacturerByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/manufacturers/")
	proxyRequest(w, fmt.Sprintf("http://localhost:3000/api/manufacturers/%s", id))
}

//frontend Handlers
func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "index.html"))
}

func carsHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "index.html"))
}

func carHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "car.html"))
}

func categoriesHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "categories.html"))
}

func categoryHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "category.html"))
}

func manufacturersHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "manufacturers.html"))
}

func manufacturerHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("frontend", "manufacturer.html"))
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