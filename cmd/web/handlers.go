package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"blogAPI.ukiran03/internal/models"
)

// listArticles
func (app *application) home(w http.ResponseWriter, r *http.Request) {
	articles, err := app.articles.Latest()
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	for _, article := range articles {
		fmt.Fprintf(w, "%+v\n", article)
	}
	// files := []string{
	// 	"./ui/html/pages/home.tmpl",
	// 	"./ui/html/base.tmpl",
	// }

	// ts, err := template.ParseFiles(files...)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// 	return
	// }

	// err = ts.ExecuteTemplate(w, "base", nil)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// }
}

func (app *application) createArticle(w http.ResponseWriter, r *http.Request) {
	title := "Learning Backends"
	content := "By reading Alex's Let's Go Books, and doing projects recommended roadmap.sh 20 Backend Project ideas"
	tags := []string{"Technology", "Status"}

	id, err := app.articles.Insert(title, content, tags)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/articles/%d", id), http.StatusSeeOther)
}

func (app *application) getArticle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	article, err := app.articles.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.NotFound(w, r)
		} else {
			app.serverError(w, r, err)
		}
	}
	fmt.Fprintf(w, "%+v", article)
}

func (app *application) updateArticle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Updating a specific Article with ID %d...", id)
}

func (app *application) deleteArticle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Deleting a specific Article with ID %d...", id)
}
