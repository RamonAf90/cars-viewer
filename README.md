# Cars Viewer 🚗

A simple web application to view and compare car information, built as an educational project for **kood/sisu** school.

## Features ✨
- Browse cars by **category** and **brand**.
- **Search functionality** in the *All Cars* page.
- **Last Seen Recently** section on the homepage (shows up after viewing cars).
- **Car Details Page**:
  - Compare cars side-by-side.
  - Watch YouTube review videos.
- Lightweight backend in Go (uses standard library).

## Technologies Used 🛠️
- **Frontend**: HTML, CSS (no frameworks).
- **Backend**: Go (standard library).
- **Data Source**: Local API serving JSON (`http://localhost:3000/`).


## Setup & Run 🚀
1. **Clone the repository**:
   ```bash
   git clone https://gitea.koodsisu.fi/rahmanamanifard/cars
   cd cars
   ```

2. **Run the backend server**:
    ```bash
    go run .
    ```

    The server will start at http://localhost:8080.

    Ensure the API is running:

    The car data API should be accessible at http://localhost:3000/ 

3. **Open in browser**:

    Visit http://localhost:8080/ to use the app.

## First-Time Notice ℹ️

The Last Seen Recently section will be empty on first launch (no cookies are set initially).

# Happy car browsing! 🏎️💨