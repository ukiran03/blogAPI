package main

import (
	"net/http"
	"path/filepath"
	"text/template"
	"time"

	"blogAPI.ukiran03/internal/models"
)

type templateSetData struct {
	CurrentYear int
	Article     models.Article
	Articles    []models.Article
	Form        any
}

func (app *application) newTemplateSetData(r *http.Request) templateSetData {
	return templateSetData{
		CurrentYear: time.Now().Year(),
	}
}

func humanDate(t time.Time) string {
	return t.Format("02 Jan 2006 at 15:04")
}

var functions = template.FuncMap{
	"humanDate": humanDate,
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}
	pages, err := filepath.Glob("./ui/html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		name := filepath.Base(page)

		// New template with "FuncMap" registered
		ts := template.New(name).Funcs(functions)
		// Parse "base" template on the new template set
		ts, err = ts.ParseFiles("./ui/html/base.tmpl")
		if err != nil {
			return nil, err
		}
		// Parse "partials" templates on this same tempalte set
		ts, err = ts.ParseGlob("./ui/html/partials/*.tmpl")
		if err != nil {
			return nil, err
		}
		// Parse "pages" templates on this same tempalte set
		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}
		cache[name] = ts
	}
	return cache, nil
}
