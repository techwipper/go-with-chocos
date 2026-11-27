package main

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strings"
)

type PageData struct {
	Input  string
	Banner string
	Result string
}

var banners map[string][]string

func loadBanner(name string) ([]string, error) {
	url := "https://acad.learn2earn.ng/api/content/root/01-edu_module/content/ascii-art/" + name + ".txt"

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(body), "\r", "")

	return strings.Split(content, "\n"), nil
}

func loadBanners() error {
	banners = make(map[string][]string)

	names := []string{
		"standard",
		"shadow",
		"thinkertoy",
	}

	for _, name := range names {
		banner, err := loadBanner(name)
		if err != nil {
			return err
		}
		banners[name] = banner
	}

	return nil
}

func generateASCII(input, bannerName string) (string, error) {
	banner, exists := banners[bannerName]
	if !exists {
		return "", fmt.Errorf("invalid banner")
	}

	input = strings.ReplaceAll(input, "\\n", "\n")
	lines := strings.Split(input, "\n")

	var result strings.Builder

	for _, line := range lines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		for i := 0; i < 8; i++ {
			for _, char := range line {
				if char < 32 || char > 126 {
					continue
				}

				index := 1 + (int(char)-32)*9 + i

				if index >= len(banner) {
					continue
				}

				result.WriteString(banner[index])
			}
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	err = tmpl.Execute(w, PageData{
		Banner: "standard",
	})
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if banner != "standard" &&
		banner != "shadow" &&
		banner != "thinkertoy" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	result, err := generateASCII(text, banner)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Input:  text,
		Banner: banner,
		Result: result,
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func main() {
	err := loadBanners()
	if err != nil {
		fmt.Println("Failed to load banners:", err)
		return
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)

	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	fmt.Println("Server running on http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
