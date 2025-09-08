package routes

import (
	"net/http"
	"news/controllers"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/fetch-news", controllers.FetchNewsHandler)
	return mux
}
