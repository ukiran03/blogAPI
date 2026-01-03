package main

import (
	"net/http"

	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	dynamic := alice.New(app.sessionManager.LoadAndSave)

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home))
	mux.Handle("GET /articles/view/{id}", dynamic.ThenFunc(app.viewArticle))
	mux.Handle("GET /articles/create", dynamic.ThenFunc(app.createArticle))
	mux.Handle("POST /articles/create", dynamic.ThenFunc(app.createArticlePost))

	// mux.HandleFunc("PUT /articles/{id}", app.updateArticle) // Update (Full)
	// mux.HandleFunc("DELETE /articles/{id}", app.deleteArticle) // Delete

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)
	return standard.Then(mux)
}
