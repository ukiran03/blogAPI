package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"blogAPI.ukiran03/internal/models"
)

// listArticles
func (app *application) home(w http.ResponseWriter, r *http.Request) {
	articles, err := app.articles.Latest()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.render(w, r, http.StatusOK, "home.tmpl", templateSetData{
		Articles: articles,
	})
}

type articleCreateForm struct {
	Title       string
	Content     string
	TagString   string
	FieldErrors map[string]string
}

func (app *application) createArticle(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateSetData(r)

	// This acts as initializer and a opputunity to set default values
	data.Form = articleCreateForm{
		Title:     "",
		TagString: "",
	}
	app.render(w, r, http.StatusOK, "create.tmpl", data)
}

func (app *application) createArticlePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form := articleCreateForm{
		Title:       r.PostForm.Get("title"),
		Content:     r.PostForm.Get("content"),
		TagString:   r.PostForm.Get("tags"),
		FieldErrors: map[string]string{},
	}

	if strings.TrimSpace(form.Title) == "" {
		form.FieldErrors["title"] = "This field cannot be blank"
	} else if utf8.RuneCountInString(form.Title) > 100 {
		form.FieldErrors["title"] = "This field cannot be more than 100 chars long"
	}
	if strings.TrimSpace(form.Content) == "" {
		form.FieldErrors["content"] = "This field cannot be blank"
	}

	if len(form.FieldErrors) > 0 {
		data := app.newTemplateSetData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "create.tmpl", data)
		return
	}

	title := form.Title
	content := form.Content
	tags := strings.Split(form.TagString, ",")
	for i, t := range tags {
		tags[i] = strings.TrimSpace(t)
	}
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

	app.render(w, r, http.StatusOK, "view.tmpl", templateSetData{
		Article: article,
	})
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
