// package distributedkv
// Go maps are NOT safe when accessed by multiple goroutines (threads).

//main means this file produces an executable program (a runnable app).
package main


// import brings in other packages from the Go standard library.
// "fmt" → lets you print text (fmt.Println, fmt.Fprintf).
// "net/http" → lets you create HTTP servers, routes, and send responses.
import (
	"fmt"
	"net/http"
)


// Creates a global map named store.
// Key type: string | Value type: string
// This is our in-memory database (key-value store).
// make creates a built-in Go data structure like map, slice, or channel.
var store = make(map[string]string)




// Defines a function that handles /put requests.
// w = the response writer (lets you send data back to the client).
// r = the request (contains URL, headers, query parameters, etc).
func putHandler(w http.ResponseWriter, r *http.Request){
	// Extracts query parameters from the URL.
	// Example URL:
	// /put?key=name&value=rohan
	// key becomes "name"
	// value becomes "rohan"
	key := r.URL.Query().Get("key")
    value := r.URL.Query().Get("value")
	if key == "" || value == "" {
        http.Error(w, "Missing key or value", http.StatusBadRequest)
        return
    }
	store[key] = value
	fmt.Fprintf(w, "Stored: %s = %s", key, value)
}
func getHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
    if key == "" {
        http.Error(w, "Missing key", http.StatusBadRequest)
        return
    }
    value, exists := store[key]
    if !exists {
        http.Error(w, "Key not found", http.StatusNotFound)
        return
    }
    fmt.Fprintf(w, value)
}


func main() {
    http.HandleFunc("/put", putHandler)
    http.HandleFunc("/get", getHandler)
    fmt.Println("Server running on :8000")
    http.ListenAndServe(":8000", nil)
}
