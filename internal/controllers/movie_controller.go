package controllers

import (
	"html/template"
	"log"
	"net/http"

	"moviegpt/internal/config"
	"moviegpt/internal/services"
)

var tmpl *template.Template

// Initialize templates safely
func InitTemplates() {
	var err error
	tmpl, err = template.ParseGlob("web/templates/*.html")
	if err != nil {
		log.Fatal("Template parsing error:", err)
	}
}

func Home(w http.ResponseWriter, r *http.Request) {
	err := tmpl.ExecuteTemplate(w, "index.html", nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func Search(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userQuery := r.FormValue("query")

		prompt := "Suggest 5 movies similar to " + userQuery +
			". Only return a clean numbered list of movie names. Do not explain anything."

		result, err := services.AskGPT(cfg.OpenAIKey, prompt)
		if err != nil {
			http.Error(w, "AI Error: "+err.Error(), 500)
			return
		}

		err = tmpl.ExecuteTemplate(w, "result.html", result)
		if err != nil {
			http.Error(w, err.Error(), 500)
		}
	}
}
