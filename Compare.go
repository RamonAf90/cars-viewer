package main

import (
	"net/http"
	"strconv"
	"encoding/json"
	"encoding/base64"
)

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

func contains(slice []int, item int) bool {
    for _, a := range slice {
        if a == item {
            return true
        }
    }
    return false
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
