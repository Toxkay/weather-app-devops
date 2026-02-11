package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Fallback API key is the one you provided; the server will prefer the RAPIDAPI_KEY environment variable if set.
const fallbackAPIKey = "0b34723ee6msha2c79c02c7152f3p160594jsn93f0248be321"
const apiHost = "open-weather13.p.rapidapi.com"

var tmpl = template.Must(template.ParseFiles("UI/login.html", "UI/dashboard.html"))

func main() {
	http.HandleFunc("/", handleLoginPage)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/dashboard", handleDashboard)
	http.HandleFunc("/fetch", handleFetch)
	http.HandleFunc("/logout", handleLogout)

	addr := ":8080"
	log.Printf("Starting server on %s — open http://localhost%s/ in your browser", addr, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func handleLoginPage(w http.ResponseWriter, r *http.Request) {
	if isLoggedIn(r) {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	tmpl.ExecuteTemplate(w, "login.html", nil)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		tmpl.ExecuteTemplate(w, "login.html", map[string]string{"Error": "Invalid form"})
		return
	}
	user := strings.TrimSpace(r.FormValue("username"))
	pass := r.FormValue("password")

	if user == "bashar" && pass == "123456" {
		c := &http.Cookie{Name: "session", Value: "1", Path: ""}
		http.SetCookie(w, c)
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	tmpl.ExecuteTemplate(w, "login.html", map[string]string{"Error": "Invalid username or password"})
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	if !isLoggedIn(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	// Render empty dashboard
	tmpl.ExecuteTemplate(w, "dashboard.html", nil)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	c := &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1}
	http.SetCookie(w, c)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleFetch(w http.ResponseWriter, r *http.Request) {
	if !isLoggedIn(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	city := strings.TrimSpace(r.FormValue("city"))
	if city == "" {
		tmpl.ExecuteTemplate(w, "dashboard.html", map[string]string{"Error": "city is required"})
		return
	}

	raw, err := fetchWeather(city)
	if err != nil {
		raw = fmt.Sprintf("error: %%v", err)
	}
	tmpl.ExecuteTemplate(w, "dashboard.html", map[string]string{"City": city, "Raw": raw})
}

func isLoggedIn(r *http.Request) bool {
	c, err := r.Cookie("session")
	if err != nil {
		return false
	}
	return c.Value == "1"
}

func fetchWeather(city string) (string, error) {
	apiKey := os.Getenv("RAPIDAPI_KEY")
	if apiKey == "" {
		apiKey = fallbackAPIKey
	}
	cityEscaped := url.QueryEscape(city)
	fullURL := fmt.Sprintf("https://%%s/city?city=%%s&lang=EN", apiHost, cityEscaped)

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Add("x-rapidapi-key", apiKey)
	req.Header.Add("x-rapidapi-host", apiHost)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}