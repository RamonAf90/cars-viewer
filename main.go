package main

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
	"strings"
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
    // 1. Initialize templates
    var err error
    templates, err = template.ParseGlob("frontend/*.html")
    if err != nil {
        log.Fatalf("Failed to parse templates: %v", err)
    }

    // 2. Start API server
    startAPIServer()

    // 3. Create main router
    mux := http.NewServeMux()

    // Static files
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./frontend"))))
    mux.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.Dir(filepath.Join("api", "img")))))

    // API endpoints
    mux.HandleFunc("/api/models", getAllModels)
    mux.HandleFunc("/api/models/", getModelByID)
    mux.HandleFunc("/api/categories", getAllCategories)
    mux.HandleFunc("/api/manufacturers", getAllManufacturers)
    
    // Frontend routes
    mux.HandleFunc("/cars", carsHandler)
    mux.HandleFunc("/car/", carHandler)
    mux.HandleFunc("/categories", categoriesHandler)
    mux.HandleFunc("/category/", categoryHandler)
    mux.HandleFunc("/manufacturers", manufacturersHandler)
    mux.HandleFunc("/manufacturer/", manufacturerHandler)
    mux.HandleFunc("/compare", compareViewHandler)
    mux.HandleFunc("/compare/add", addToCompareHandler)
    mux.HandleFunc("/compare/remove", removeFromCompareHandler)

    // Home handler with catch-all for 404
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        // List of all valid routes
        validRoutes := map[string]bool{
            "/":              true,
            "/cars":          true,
            "/categories":    true,
            "/manufacturers": true,
            "/compare":       true,
        }

        // Check if path is valid
        if r.URL.Path != "/" {
            // Check if it's a prefixed route
            isPrefixedRoute := strings.HasPrefix(r.URL.Path, "/car/") ||
                strings.HasPrefix(r.URL.Path, "/category/") ||
                strings.HasPrefix(r.URL.Path, "/manufacturer/") ||
                strings.HasPrefix(r.URL.Path, "/static/") ||
                strings.HasPrefix(r.URL.Path, "/images/") ||
                strings.HasPrefix(r.URL.Path, "/api/")

            if !isPrefixedRoute && !validRoutes[r.URL.Path] {
                renderNotFoundPage(w, r, "404 - Page Not Found\nThe page you're looking for doesn't exist.")
                return
            }
        }
        
        // If it's a valid route, call the appropriate handler
        switch r.URL.Path {
        case "/":
            homeHandler(w, r)
        default:
            // This should theoretically never be reached
            renderNotFoundPage(w, r, "404 - Page Not Found\nInvalid request path.")
        }
    })

    // Error handling
    mux.HandleFunc("/500", func(w http.ResponseWriter, r *http.Request) {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
    })

    log.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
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