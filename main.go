package main

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
)

type Car struct {
    ID             int                    `json:"id"`
    Name           string                 `json:"name"`
    ManufacturerID int                    `json:"manufacturerId"`
    CategoryID     int                    `json:"categoryId"`
    Year           int                    `json:"year"`
    Image          string                 `json:"image"`
    Specifications map[string]interface{} `json:"specifications"`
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

type Comparison struct {
    CarIDs []int `json:"carIds"`
}

var (
	templates *template.Template
)

func main() {

	//  1. Initialize templates
	var err error
	templates, err = template.ParseGlob("frontend/*.html")
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	// 2. Start API server
	startAPIServer()

	// 3. Setup routes
	http.Handle("/static/", http.StripPrefix("/static/", 
		http.FileServer(http.Dir("./frontend"))))
	http.Handle("/images/", http.StripPrefix("/images/",
		http.FileServer(http.Dir(filepath.Join("api", "img")))))

	// 4. API endpoints
	http.HandleFunc("/api/models", getAllModels)
	http.HandleFunc("/api/models/", getModelByID)
	http.HandleFunc("/api/categories", getAllCategories)
	http.HandleFunc("/api/manufacturers", getAllManufacturers)
	
	
	// 5. Frontend routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/cars", carsHandler)
	http.HandleFunc("/car/", carHandler)
	http.HandleFunc("/categories", categoriesHandler)
	http.HandleFunc("/category/", categoryHandler)
	http.HandleFunc("/manufacturers", manufacturersHandler)
	http.HandleFunc("/manufacturer/", manufacturerHandler)
	http.HandleFunc("/compare", compareViewHandler)
	http.HandleFunc("/compare/add", addToCompareHandler)
	http.HandleFunc("/compare/remove", removeFromCompareHandler)

	// Error handling
	http.HandleFunc("/500", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	})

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