package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"bytes"
	"strconv"
	"encoding/base64"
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

//frontend Handlers
func homeHandler(w http.ResponseWriter, r *http.Request) {
    lastSeenCars := getLastSeenCars(r)
    
    data := struct {
        LastSeenCars []Car
    }{
        LastSeenCars: lastSeenCars,
    }

	if err := templates.ExecuteTemplate(w, "index.html", data); err != nil {
        log.Printf("Template error: %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}

func carsHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("http://localhost:3000/api/models")
	if err != nil {
		http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var cars []Car
	body, _ := io.ReadAll(resp.Body)
	
	// Remove any unexpected characters
	body = bytes.TrimSpace(body)
	body = bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))
	
	if err := json.Unmarshal(body, &cars); err != nil {
		log.Printf("Error decoding cars: %v\nRaw data: %s", err, string(body))
		http.Error(w, "Invalid car data", http.StatusInternalServerError)
		return
	}

	data := struct {
		Cars []Car
	}{
		Cars: cars,
	}

	if err := templates.ExecuteTemplate(w, "cars.html", data); err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}

func carHandler(w http.ResponseWriter, r *http.Request) {

	id := strings.TrimPrefix(r.URL.Path, "/car/")
	
	resp, err := http.Get("http://localhost:3000/api/models/" + id)
	if err != nil {
        log.Printf("Error fetching car: %v", err)
		http.Error(w, "Failed to fetch car", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	body = bytes.TrimSpace(body)
	
	var car Car
	if err := json.Unmarshal(body, &car); err != nil {
		log.Printf("Error decoding car: %v\nRaw data: %s", err, string(body))
		http.Error(w, "Invalid car data", http.StatusInternalServerError)
		return
	}

    carID, _ := strconv.Atoi(id)
    setLastSeenCars(w, r, carID)
    log.Printf("Car %d added to last seen", carID)
	log.Printf("Successfully decoded car: %+v", car)
	
	if err := templates.ExecuteTemplate(w, "car.html", car); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
	}

	tmpl := templates.Lookup("car.html")
	if tmpl == nil {
    	log.Fatal("car.html template not found")
	} else {
    	log.Printf("Template found: %v", tmpl.Name())
	}
}

func categoriesHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("http://localhost:3000/api/categories")
	if err != nil {
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var categories []Category
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		http.Error(w, "Invalid categories data", http.StatusInternalServerError)
		return
	}

	if err := templates.ExecuteTemplate(w, "categories.html", categories); err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}

func categoryHandler(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/category/")
    
    // Get category info
    catResp, err := http.Get("http://localhost:3000/api/categories/" + id)
    if err != nil {
        http.Error(w, "Failed to fetch category", http.StatusInternalServerError)
        return
    }
	defer catResp.Body.Close()

    var category Category
    if err := json.NewDecoder(catResp.Body).Decode(&category); err != nil {
        http.Error(w, "Invalid category data", http.StatusInternalServerError)
        return
    }

    // Get all cars
    carsResp, err := http.Get("http://localhost:3000/api/models")
    if err != nil {
        http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
        return
    }
    defer carsResp.Body.Close()

    var allCars []Car
    if err := json.NewDecoder(carsResp.Body).Decode(&allCars); err != nil {
        http.Error(w, "Invalid car data", http.StatusInternalServerError)
        return
    }

    // Filter cars by category
    var filteredCars []Car
    for _, car := range allCars {
        if car.CategoryID == category.ID {
            filteredCars = append(filteredCars, car)
        }
    }

    data := struct {
		Category Category
		Cars     []Car
	}{
		Category: category,
		Cars:     filteredCars,
	}

	if err := templates.ExecuteTemplate(w, "category.html", data); err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}
func manufacturersHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("http://localhost:3000/api/manufacturers")
	if err != nil {
		http.Error(w, "Failed to fetch manufacturers", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var manufacturers []Manufacturer
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &manufacturers); err != nil {
		http.Error(w, "Invalid manufacturers data", http.StatusInternalServerError)
		return
	}

	if err := templates.ExecuteTemplate(w, "manufacturers.html", manufacturers); err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}


func manufacturerHandler(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/manufacturer/")
    
    // Get manufacturer info
    manResp, err := http.Get("http://localhost:3000/api/manufacturers/" + id)
    if err != nil {
        http.Error(w, "Failed to fetch manufacturer", http.StatusInternalServerError)
        return
    }
    defer manResp.Body.Close()

    var manufacturer Manufacturer
    if err := json.NewDecoder(manResp.Body).Decode(&manufacturer); err != nil {
        http.Error(w, "Invalid manufacturer data", http.StatusInternalServerError)
        return
    }

    // Get all cars
    carsResp, err := http.Get("http://localhost:3000/api/models")
    if err != nil {
        http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
        return
    }
    defer carsResp.Body.Close()

    var allCars []Car
    if err := json.NewDecoder(carsResp.Body).Decode(&allCars); err != nil {
        http.Error(w, "Invalid car data", http.StatusInternalServerError)
        return
    }

    // Filter cars by manufacturer
    var filteredCars []Car
    for _, car := range allCars {
        if car.ManufacturerID == manufacturer.ID {
            filteredCars = append(filteredCars, car)
        }
    }

    data := struct {
        Manufacturer Manufacturer
        Cars         []Car
    }{
        Manufacturer: manufacturer,
        Cars:         filteredCars,
    }

    if err := templates.ExecuteTemplate(w, "manufacturer.html", data); err != nil {
        http.Error(w, "Template error", http.StatusInternalServerError)
    }
}

func addToCompareHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    carID, err := strconv.Atoi(r.FormValue("carId"))
    if err != nil {
        http.Error(w, "Invalid Car ID", http.StatusBadRequest)
        return
    }

    carIDs, _ := getComparisonCookie(r)
    if carIDs == nil {
        carIDs = []int{}
    }

    if !contains(carIDs, carID) {
        carIDs = append(carIDs, carID)
        setComparisonCookie(w, carIDs)
    }

    http.Redirect(w, r, "/compare", http.StatusSeeOther)
}

func removeFromCompareHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    carID, err := strconv.Atoi(r.FormValue("carId"))
    if err != nil {
        http.Error(w, "Invalid Car ID", http.StatusBadRequest)
        return
    }

    carIDs, err := getComparisonCookie(r)
    if err != nil {
        http.Redirect(w, r, "/compare", http.StatusSeeOther)
        return
    }

    newCarIDs := []int{}
    for _, id := range carIDs {
        if id != carID {
            newCarIDs = append(newCarIDs, id)
        }
    }

    setComparisonCookie(w, newCarIDs)
    http.Redirect(w, r, "/compare", http.StatusSeeOther)
}

func compareViewHandler(w http.ResponseWriter, r *http.Request) {

	carIDs, _ := getComparisonCookie(r)
    var cars []Car

    if carIDs != nil {
        
        for _, id := range carIDs {
            resp, err := http.Get(fmt.Sprintf("http://localhost:3000/api/models/%d", id))
            if err != nil {
                continue
            }

            var car Car
            if err := json.NewDecoder(resp.Body).Decode(&car); err != nil {
                resp.Body.Close()
                continue
            }
            resp.Body.Close()
            cars = append(cars, car)
        }
    }

    data := struct {
        Cars []Car
    }{
        Cars: cars,
    }

    if err := templates.ExecuteTemplate(w, "compare.html", data); err != nil {
        http.Error(w, "Template error", http.StatusInternalServerError)
    }
}

func contains(slice []int, item int) bool {
    for _, a := range slice {
        if a == item {
            return true
        }
    }
    return false
}

func removeFromSlice(slice []int, item int) []int {
    for i, a := range slice {
        if a == item {
            return append(slice[:i], slice[i+1:]...)
        }
    }
    return slice
}

func setComparisonCookie(w http.ResponseWriter, carIDs []int) {
    jsonData, _ := json.Marshal(carIDs)
    encodedValue := base64.URLEncoding.EncodeToString(jsonData)
    
    http.SetCookie(w, &http.Cookie{
        Name:     "comparison",
        Value:    encodedValue,
        Path:     "/",
        MaxAge:   86400, // 1 day
        HttpOnly: true,
        Secure:   false,  // Set to true if using HTTPS
        SameSite: http.SameSiteLaxMode,
    })
}

func getComparisonCookie(r *http.Request) ([]int, error) {
    cookie, err := r.Cookie("comparison")
    if err != nil {
        return nil, err
    }

    decodedValue, err := base64.URLEncoding.DecodeString(cookie.Value)
    if err != nil {
        return nil, err
    }

    var carIDs []int
    if err := json.Unmarshal(decodedValue, &carIDs); err != nil {
        return nil, err
    }

    return carIDs, nil
}

// تابع برای ذخیره آخرین خودروهای مشاهده شده
func setLastSeenCars(w http.ResponseWriter, r *http.Request, carID int) {
    // دریافت لیست فعلی
    var lastSeen []int
    if cookie, err := r.Cookie("last_seen"); err == nil {
        if err := json.Unmarshal([]byte(cookie.Value), &lastSeen); err != nil {
            log.Printf("Error unmarshaling last_seen cookie: %v", err)
        }
    }

    // اضافه کردن خودرو جدید (جلوگیری از تکراری)
    newLastSeen := []int{carID}
    for _, id := range lastSeen {
        if id != carID {
            newLastSeen = append(newLastSeen, id)
        }
    }

    // محدود کردن به 3 مورد
    if len(newLastSeen) > 3 {
        newLastSeen = newLastSeen[:3]
    }

    // ذخیره در کوکی
    jsonData, err := json.Marshal(newLastSeen)
    if err != nil {
        log.Printf("Error marshaling last_seen data: %v", err)
        return
    }

    http.SetCookie(w, &http.Cookie{
        Name:   "last_seen",
        Value:  string(jsonData),
        Path:   "/",
        MaxAge: 604800, // 7 روز
    })
    log.Printf("Updated last_seen cookie: %v", newLastSeen)
}

// تابع برای دریافت آخرین خودروهای مشاهده شده
func getLastSeenCars(r *http.Request) []Car {
    cookie, err := r.Cookie("last_seen")
    if err != nil {
        log.Println("No last_seen cookie found (this is normal for first visit)")
        return nil
    }

    var carIDs  []int
    if err := json.Unmarshal([]byte(cookie.Value), &carIDs); err != nil {
        log.Printf("Error unmarshaling last_seen cookie: %v", err)
        return nil
    }

    var cars []Car
    for _, id := range carIDs {
        resp, err := http.Get(fmt.Sprintf("http://localhost:3000/api/models/%d", id))
        if err != nil {
            log.Printf("(cookie)Error fetching car %d: %v", id, err)
            continue
        }

        var car Car
        if err := json.NewDecoder(resp.Body).Decode(&car); err != nil {
            resp.Body.Close()
            log.Printf("Error decoding car %d: %v", id, err)
            continue
        }
        resp.Body.Close()
        cars = append(cars, car)
    }
    log.Printf("Loaded %d last seen cars", len(cars))
    return cars
}