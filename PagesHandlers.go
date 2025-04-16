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
    searchQuery := r.URL.Query().Get("q")
    
    // دریافت اطلاعات خودروها
    carsResp, err := http.Get("http://localhost:3000/api/models")
    if err != nil {
        log.Printf("Error fetching cars: %v", err)
        renderNotFoundPage(w, r, "Failed to fetch cars list")
        return
    }
    defer carsResp.Body.Close()

    if carsResp.StatusCode != http.StatusOK {
        log.Printf("Cars API returned status: %d", carsResp.StatusCode)
        renderNotFoundPage(w, r, "Car service unavailable")
        return
    }

    var allCars []Car
    if err := json.NewDecoder(carsResp.Body).Decode(&allCars); err != nil {
        log.Printf("Error decoding cars: %v", err)
        renderNotFoundPage(w, r, "Invalid car data format")
        return
    }

    // دریافت اطلاعات manufacturers
    manResp, err := http.Get("http://localhost:3000/api/manufacturers")
    if err != nil {
        log.Printf("Error fetching manufacturers: %v", err)
        renderNotFoundPage(w, r, "Failed to fetch manufacturers list")
        return
    }
    defer manResp.Body.Close()

    if manResp.StatusCode != http.StatusOK {
        log.Printf("Manufacturers API returned status: %d", manResp.StatusCode)
        renderNotFoundPage(w, r, "Manufacturer service unavailable")
        return
    }

    var manufacturers []Manufacturer
    if err := json.NewDecoder(manResp.Body).Decode(&manufacturers); err != nil {
        log.Printf("Error decoding manufacturers: %v", err)
        renderNotFoundPage(w, r, "Invalid manufacturer data format")
        return
    }

    // دریافت اطلاعات categories
    catResp, err := http.Get("http://localhost:3000/api/categories")
    if err != nil {
        log.Printf("Error fetching categories: %v", err)
        renderNotFoundPage(w, r, "Failed to fetch categories list")
        return
    }
    defer catResp.Body.Close()

    if catResp.StatusCode != http.StatusOK {
        log.Printf("Categories API returned status: %d", catResp.StatusCode)
        renderNotFoundPage(w, r, "Category service unavailable")
        return
    }

    var categories []Category
    if err := json.NewDecoder(catResp.Body).Decode(&categories); err != nil {
        log.Printf("Error decoding categories: %v", err)
        renderNotFoundPage(w, r, "Invalid category data format")
        return
    }

    // ایجاد مپ برای جستجوی سریع
    manMap := make(map[int]Manufacturer)
    for _, m := range manufacturers {
        manMap[m.ID] = m
    }

    catMap := make(map[int]Category)
    for _, c := range categories {
        catMap[c.ID] = c
    }

    // فیلتر خودروها
    var filteredCars []Car
    if searchQuery != "" {
        query := strings.ToLower(searchQuery)
        for _, car := range allCars {
            manufacturer := manMap[car.ManufacturerID]
            category := catMap[car.CategoryID]
            
            // تبدیل فیلدهای عددی به رشته برای جستجو
            yearStr := strconv.Itoa(car.Year)
            foundingYearStr := strconv.Itoa(manufacturer.FoundingYear)
            
            // جستجو در تمام فیلدهای مرتبط
            if strings.Contains(strings.ToLower(car.Name), query) ||
               strings.Contains(yearStr, query) ||
               strings.Contains(strings.ToLower(manufacturer.Name), query) ||
               strings.Contains(strings.ToLower(manufacturer.Country), query) ||
               strings.Contains(foundingYearStr, query) ||
               strings.Contains(strings.ToLower(category.Name), query) {
                filteredCars = append(filteredCars, car)
            }
        }
    } else {
        filteredCars = allCars
    }

    // آماده کردن داده برای نمایش
    enhancedCars := make([]struct {
        Car          Car
        Manufacturer Manufacturer
        Category     Category
    }, len(filteredCars))

    for i, car := range filteredCars {
        enhancedCars[i] = struct {
            Car          Car
            Manufacturer Manufacturer
            Category     Category
        }{
            Car:          car,
            Manufacturer: manMap[car.ManufacturerID],
            Category:     catMap[car.CategoryID],
        }
    }

    data := struct {
        Cars        []struct {
            Car          Car
            Manufacturer Manufacturer
            Category     Category
        }
        SearchQuery string
        HasResults  bool
    }{
        Cars:        enhancedCars,
        SearchQuery: searchQuery,
        HasResults:  len(filteredCars) > 0,
    }

    if err := templates.ExecuteTemplate(w, "cars.html", data); err != nil {
        log.Printf("Template error: %v", err)
        renderNotFoundPage(w, r, "Failed to display cars page")
    }
}

/* func carsHandler(w http.ResponseWriter, r *http.Request) {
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
} */

func carHandler(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/car/")

    carID, err := strconv.Atoi(id)
    if err != nil {
        renderNotFoundPage(w, r, "404 - Invalid Car ID\nThe Car ID format is incorrect")
        return
    }
    
    resp, err := http.Get("http://localhost:3000/api/models/" + id)
    if err != nil {
        log.Printf("Error fetching car: %v", err)
        renderNotFoundPage(w, r, "404 - Car Service Unavailable\nFailed to connect to Car service")
        return
    }
    defer resp.Body.Close()

    if resp.StatusCode == http.StatusNotFound {
        renderNotFoundPage(w, r, "404 - Car Not Found\nThe car you're looking for doesn't exist in our database")
        return
    }

    if resp.StatusCode != http.StatusOK {
        log.Printf("API returned unexpected status: %d", resp.StatusCode)
        renderNotFoundPage(w, r, "404 - Car service unavailable\nFailed to fetch car information")
        return
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Printf("Error reading response: %v", err)
        renderNotFoundPage(w, r, "404 - Failed to read car data\nUnable to process the car data")
        return
    }
    body = bytes.TrimSpace(body)
    
    var car Car
    if err := json.Unmarshal(body, &car); err != nil {
        log.Printf("Error decoding car: %v\nRaw data: %s", err, string(body))
        renderNotFoundPage(w, r, "404 - Invalid car data format\nThe car data format is invalid")
        return
    }

    setLastSeenCars(w, r, carID)
    log.Printf("Car %d added to last seen", carID)
    
    if err := templates.ExecuteTemplate(w, "car.html", car); err != nil {
        log.Printf("Template error: %v", err)
        renderNotFoundPage(w, r, "404 - Failed to display car page\nUnable to render the car page")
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

    if _, err := strconv.Atoi(id); err != nil {
        renderNotFoundPage(w, r, "404 - Invalid Category ID\nThe category ID format is incorrect")
        return
    }
    
    // Get category info
    catResp, err := http.Get("http://localhost:3000/api/categories/" + id)
    if err != nil {
        log.Printf("Error fetching category: %v", err)
        renderNotFoundPage(w, r, "404 - Category Service Unavailable\nFailed to connect to category service")
        return
    }
	defer catResp.Body.Close()

     // Check if category exists
     if catResp.StatusCode == http.StatusNotFound {
        renderNotFoundPage(w, r, "404 - Category Not Found\nThe category you're looking for doesn't exist in our database")
        return
    }

    if catResp.StatusCode != http.StatusOK {
        log.Printf("Category API returned status: %d", catResp.StatusCode)
        renderNotFoundPage(w, r, "404 - Category Error\nFailed to fetch category information")
        return
    }

    var category Category
    if err := json.NewDecoder(catResp.Body).Decode(&category); err != nil {
        log.Printf("Error decoding category: %v", err)
        renderNotFoundPage(w, r, "404 - Invalid Category Data\nThe category data format is invalid")
        return
    }

    // Get all cars
    carsResp, err := http.Get("http://localhost:3000/api/models")
    if err != nil {
        log.Printf("Error fetching cars: %v", err)
        renderNotFoundPage(w, r, "404 - Cars Service Unavailable\nFailed to fetch cars list")
        return
    }
    defer carsResp.Body.Close()

    if carsResp.StatusCode != http.StatusOK {
        log.Printf("Cars API returned status: %d", carsResp.StatusCode)
        renderNotFoundPage(w, r, "404 - Cars Error\nFailed to fetch cars information")
        return
    }

    var allCars []Car
    if err := json.NewDecoder(carsResp.Body).Decode(&allCars); err != nil {
        log.Printf("Error decoding cars: %v", err)
        renderNotFoundPage(w, r, "404 - Invalid Cars Data\nThe cars data format is invalid")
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
        log.Printf("Template error: %v", err)
        renderNotFoundPage(w, r, "404 - Page Error\nFailed to display category page")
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
    
     // Validate manufacturer ID
     if _, err := strconv.Atoi(id); err != nil {
        renderNotFoundPage(w, r, "404 - Invalid Manufacturer ID\nThe manufacturer ID format is incorrect")
        return
    }

    // Get manufacturer info
    manResp, err := http.Get("http://localhost:3000/api/manufacturers/" + id)
    if err != nil {
         log.Printf("Error fetching manufacturer: %v", err)
        renderNotFoundPage(w, r, "404 - Manufacturer Service Unavailable\nFailed to connect to manufacturer service")
        return
    }
    defer manResp.Body.Close()

     // Check if manufacturer exists
     if manResp.StatusCode == http.StatusNotFound {
        renderNotFoundPage(w, r, "404 - Manufacturer Not Found\nThe manufacturer you're looking for doesn't exist in our database")
        return
    }

    if manResp.StatusCode != http.StatusOK {
        log.Printf("Manufacturer API returned status: %d", manResp.StatusCode)
        renderNotFoundPage(w, r, "404 - Manufacturer Error\nFailed to fetch manufacturer information")
        return
    }

    var manufacturer Manufacturer
    if err := json.NewDecoder(manResp.Body).Decode(&manufacturer); err != nil {
        log.Printf("Error decoding manufacturer: %v", err)
        renderNotFoundPage(w, r, "404 - Invalid Manufacturer Data\nThe manufacturer data format is invalid")
        return
    }

    // Get all cars
    carsResp, err := http.Get("http://localhost:3000/api/models")
    if err != nil {
        log.Printf("Error fetching cars: %v", err)
        renderNotFoundPage(w, r, "404 - Cars Service Unavailable\nFailed to fetch cars list")
        return
    }
    defer carsResp.Body.Close()

    if carsResp.StatusCode != http.StatusOK {
        log.Printf("Cars API returned status: %d", carsResp.StatusCode)
        renderNotFoundPage(w, r, "404 - Cars Error\nFailed to fetch cars information")
        return
    }

    var allCars []Car
    if err := json.NewDecoder(carsResp.Body).Decode(&allCars); err != nil {
        log.Printf("Error decoding cars: %v", err)
        renderNotFoundPage(w, r, "404 - Invalid Cars Data\nThe cars data format is invalid")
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
        log.Printf("Template error: %v", err)
        renderNotFoundPage(w, r, "404 - Page Error\nFailed to display manufacturer page")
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

func renderNotFoundPage(w http.ResponseWriter, r *http.Request, message string) {
    
    parts := strings.SplitN(message, "\n", 2)
    title := parts[0]
    description := ""
    if len(parts) > 1 {
        description = parts[1]
    }

    data := struct {
        Title       string
        Description string
    }{
        Title:       title,
        Description: description,
    }
    
    w.WriteHeader(http.StatusNotFound)
    if err := templates.ExecuteTemplate(w, "not_found.html", data); err != nil {
        log.Printf("Error rendering not_found template: %v", err)
        http.Error(w, "Not Found", http.StatusNotFound)
    }
}