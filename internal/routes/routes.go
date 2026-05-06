package routes

import (
	"net/http"

	"moviegpt/internal/config"
	"moviegpt/internal/controllers"
	"moviegpt/internal/middleware"

	"github.com/gorilla/mux"
)

func Setup(cfg *config.Config) *mux.Router {
	r := mux.NewRouter()

	r.Use(middleware.Logger)

	r.HandleFunc("/", controllers.Home).Methods("GET")
	r.HandleFunc("/search", controllers.Search(cfg)).Methods("POST")

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/",
		http.FileServer(http.Dir("./web/static"))))

	return r
}
