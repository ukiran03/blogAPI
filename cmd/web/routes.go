package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /", app.home) // List all or filter
	mux.HandleFunc("POST /articles", app.createArticle)
	mux.HandleFunc("GET /articles/{id}", app.getArticle)       // View one
	mux.HandleFunc("PUT /articles/{id}", app.updateArticle)    // Update (Full)
	mux.HandleFunc("DELETE /articles/{id}", app.deleteArticle) // Delete
	return mux
}
