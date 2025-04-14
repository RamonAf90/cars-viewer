package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func setLastSeenCars(w http.ResponseWriter, r *http.Request, carID int) {
    
    var lastSeen []int
    if cookie, err := r.Cookie("last_seen"); err == nil {
        if err := json.Unmarshal([]byte(cookie.Value), &lastSeen); err != nil {
            log.Printf("Error unmarshaling last_seen cookie: %v", err)
        }
    }

    newLastSeen := []int{carID}
    for _, id := range lastSeen {
        if id != carID {
            newLastSeen = append(newLastSeen, id)
        }
    }

    if len(newLastSeen) > 3 {
        newLastSeen = newLastSeen[:3]
    }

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