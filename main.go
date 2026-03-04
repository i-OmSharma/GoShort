package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

//Structure of URL --> url model
// 
// URL represents a stored URL record in the system
// it contains original URL and generated short URL
type URL struct{
	ID string `json:"id"`  //unique idenmtifier(same as short code)
	OriginalURL string `json:"original_url"` // full roiginal URL
	ShortURL string `json:"short_url"` //shortened URL code 
	CreationDate time.Time `json:"creation_date"`// time when url was created
}

//In Memo DB
// key -> short URL ID
// Value -> URL struct
var urlDB = make(map[string]URL)

//Generating short URL --> OriginalURL --> hash MD5 --> convert hex to hash string --> take first 8 digit hash
func generateShortURL(OriginalURL string) string {
	
	hasher := md5.New()
	
	// write original URL bytes into hash
	hasher.Write([]byte(OriginalURL))
	// fmt.Println("hasher:", hasher)
	
	// generate hash result
	hash := hasher.Sum(nil)
	
	// Convert hash bytes to readable hex string
	shortUrl := hex.EncodeToString(hash)
	
	//return only first 8 characters
	return shortUrl[:8]
	
}

//Creat a short URL entry and store in DB  
// 1. Generate short url 
// 2. create URL struct
// 3. save it into in-memory map
func createURL(originalURL string) string{
	shortURL := generateShortURL(originalURL)
	id := shortURL
	urlDB[id] = URL{
		ID: id,
		OriginalURL: originalURL,
		ShortURL: shortURL,
		CreationDate: time.Now(),
	}
	return shortURL
}


// Fetch URL From DB
// getURL retrives the original URL usig the short id
// returns error if ID doesn't exist 
func getURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if!ok {
		return URL{}, errors.New("URL NOT FOUND")
	}
	return url, nil
}


//Create hsort URL
// handles POST request to create short URL
// POST/


func shortURLHandler(w http.ResponseWriter, r *http.Request) {
	
	// struct to decode incoming JOSN request
	var data struct {
		URL string `json:"url"`
	}
	// Decode request body
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	//generate short URL
	shortURL := createURL(data.URL)
	// fmt.Fprintf(w, shortURL)
	
	// Response structure
	response := struct{
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL}
	
	//set response Header
	w.Header().Set("Content-Type", "application/json")
	
	//send json response 
	json.NewEncoder(w).Encode(response)
}











//Redirect to original Function 
// Handle redirect Request
// Extract Id adn redirect user to Original URL
func redirectURLhandler(w http.ResponseWriter, r *http.Request){
	id := r.URL.Path[len("/redirect/"):]
	url, err := getURL(id);
	if err != nil {
		http.Error(w, "invalid request", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}


//////////////////////////////////////////////////////////////////////////////////////////////

// Root Endpoint Handler
// Simple test endpoint 
// GET/ 
func handler (w http.ResponseWriter, r *http.Request){
	fmt.Println("GET method")
	w.Write([]byte("Hello World"))//for simple string
	// fmt.Fprintf(w, "Hello World") // for formatted string
}

//////////////////////////////////////////////////////////////////////////////////////////////////
func main() {
	fmt.Println("URL Shortner Starting...")
	// OriginalURL := "https://go.dev/doc/tutorial/getting-started"
	// shortUrl:= generateShortURL(OriginalURL)
	// fmt.Println("Final short url:",shortUrl)
	
	
	
	// Regester the hasdler function to handle all requests to the root URL("/")
	http.HandleFunc("/", handler)
	http.HandleFunc("/shorten", shortURLHandler)
	http.HandleFunc("/redirect/", redirectURLhandler)
	
	//Seting up server
	fmt.Println("Starting server on Port 3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error on staring server:", err)
	}
	
}