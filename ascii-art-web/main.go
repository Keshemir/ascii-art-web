package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"ascii-art-web/processor"
)

type PageData struct {
	Result string
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/ascii-art", asciiHandler)

	fmt.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	renderTemplate(w, "")
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate banner selection
	if banner != "standart" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "400 Bad Request: Invalid banner", http.StatusBadRequest)
		return
	}

	// Logic to generate ASCII
	result, err := processor.Generate(text, banner)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "404 Not Found: Banner file missing", http.StatusNotFound)
		} else {
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	renderTemplate(w, result)
}

func renderTemplate(w http.ResponseWriter, result string) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, PageData{Result: result})
}