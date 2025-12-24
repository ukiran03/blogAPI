package main

import (
	"net/http"

	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /articles/view/{id}", app.getArticle)
	mux.HandleFunc("GET /articles/create", app.createArticle)
	mux.HandleFunc("POST /articles/create", app.createArticlePost)

	// mux.HandleFunc("PUT /articles/{id}", app.updateArticle) // Update (Full)
	// mux.HandleFunc("DELETE /articles/{id}", app.deleteArticle) // Delete

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)
	return standard.Then(mux)
}
