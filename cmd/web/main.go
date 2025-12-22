package main

import (
	"database/sql"
	"flag"
	"log/slog"
	"net/http"
	"os"

	"blogAPI.ukiran03/internal/models"
	_ "github.com/go-sql-driver/mysql"
)

type application struct {
	logger   *slog.Logger          // logging layer
	articles *models.ArticlesModel // data access layer
}

func main() {
	addr := flag.String("addr", ":4001", "HTTP network address")
	dsn := flag.String(
		"dsn",
		"web:web@/blogapi?parseTime=true",
		"MySQL(MariaDB) data source name",
	)
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	app := &application{
		logger:   logger,
		articles: &models.ArticlesModel{DB: db},
	}

	logger.Info("starting server", slog.String("addr", *addr))
	err = http.ListenAndServe(":4001", app.routes())
	logger.Error(err.Error())
	os.Exit(1)
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
