package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"fmt"
)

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

    if resp.StatusCode == http.StatusNotFound {
        http.Error(w, "Car not found", http.StatusNotFound)
        return
    }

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
    
    if err := templates.ExecuteTemplate(w, "car.html", car); err != nil {
        log.Printf("Template error: %v", err)
        http.Error(w, "Template error", http.StatusInternalServerError)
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


func compareViewHandler(w http.ResponseWriter, r *http.Request) {

	carIDs, _ := getComparisonCookie(r)
    var cars []Car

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

    data := struct {
        Cars []Car
    }{
        Cars: cars,
    }

    if err := templates.ExecuteTemplate(w, "compare.html", data); err != nil {
        http.Error(w, "Template error", http.StatusInternalServerError)
    }
}
