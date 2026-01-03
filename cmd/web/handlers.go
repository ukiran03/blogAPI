package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"blogAPI.ukiran03/internal/models"
	"blogAPI.ukiran03/internal/validator"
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

func (app *application) createArticle(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateSetData(r)

	// This acts as initializer and a opputunity to set default values
	data.Form = articleCreateForm{
		Title:     "",
		TagString: "",
	}
	app.render(w, r, http.StatusOK, "create.tmpl", data)
}

type articleCreateForm struct {
	Title               string `form:"title"`
	Content             string `form:"content"`
	TagString           string `form:"tags"`
	validator.Validator `form:"-"`
}

func (app *application) createArticlePost(w http.ResponseWriter, r *http.Request) {
	var form articleCreateForm

	err := app.decodePostForm(&form, r)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Title),
		"title", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Title, 100),
		"title", "This field cannot be more than 100 chars long")
	form.CheckField(validator.NotBlank(form.Content),
		"content", "This field cannot be blank")

	if !form.Valid() {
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
	app.sessionManager.Put(r.Context(), "flash", "Snippet successfully created!")
	http.Redirect(w, r, fmt.Sprintf("/articles/view/%d", id), http.StatusSeeOther)
}

func (app *application) viewArticle(w http.ResponseWriter, r *http.Request) {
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

	data := app.newTemplateSetData(r)
	data.Article = article
	app.render(w, r, http.StatusOK, "view.tmpl", data)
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
