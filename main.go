package main

import (
	"net/http"
	"html/template"
	"os"
	"strings"
)

type PageData struct {
	Result string
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)
	http.ListenAndServe(":8080", nil)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	text := r.FormValue("text")
	banner := r.FormValue("banner")
	if text == "" || banner == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	for _, ch := range text {
		if ch < 32 || ch > 126 {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
	}

	content, err := loadBanner("banners/" + banner + ".txt")
	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	bannerContent := printAscii(text, content)
	data := PageData{Result: bannerContent}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}


func loadBanner(fileName string) (map[rune][]string, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
	    lines[i] = strings.TrimRight(line, "\r")
	}

	result := make(map[rune][]string)

	for i := 0; i < 95; i++ {
		r := rune(32 + i)
		start := i*9 + 1
		result[r] = lines[start : start+8]
	}
	
	return result, nil
}

func printAscii(text string, banner map[rune][]string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
    	lines[i] = strings.TrimRight(line, "\r")
	}
	
	var sb strings.Builder
	for _, line := range lines {
		for row := 0; row < 8; row++ {
			for _, ch := range line {
				sb.WriteString(banner[ch][row])
			}
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
