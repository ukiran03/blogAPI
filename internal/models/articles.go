package models

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Article struct {
	ID      int
	Title   string
	Tags    []string
	Content string
	Created time.Time
}

// Define a ArticlesModel type which wraps a sql.DB connection pool.
type ArticlesModel struct {
	DB *sql.DB
}

func (m *ArticlesModel) Insert(title, content string, tags []string) (int, error) {
	// Start a Transaction
	tx, err := m.DB.Begin()
	if err != nil {
		return 0, err
	}
	// defer a rollback, to clean only when we encounter an error and
	// return early
	defer tx.Rollback()

	// Insert into "posts" table
	stmt := `INSERT INTO posts (title, content) VALUES(?, ?)`
	result, err := tx.Exec(stmt, title, content)
	if err != nil {
		return 0, err
	}
	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if len(tags) > 0 {
		// Insert into "tags" table
		placeholders := make([]string, len(tags))
		tagValues := make([]any, len(tags))
		for i, tag := range tags {
			placeholders[i] = "(?)"
			tagValues[i] = tag
		}
		insertTagStmt := fmt.Sprintf(
			"INSERT IGNORE INTO tags (name) VALUES %s",
			strings.Join(placeholders, ","),
		)
		if _, err := tx.Exec(insertTagStmt, tagValues...); err != nil {
			return 0, err
		}
		// Select from tags to get their IDs
		selectStmt := fmt.Sprintf(
			"SELECT name, id FROM tags WHERE name IN (%s)",
			strings.Join(placeholders, ","),
		)
		selectStmt = strings.ReplaceAll(selectStmt, "(?)", "?")
		rows, err := tx.Query(selectStmt, tagValues...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()

		// Insert into "post_tags" table
		ptPlaceholders := make([]string, 0, len(tags))
		ptValues := make([]any, 0, len(tags)*2)

		for rows.Next() {
			var tagName string
			var tagId int64
			if err := rows.Scan(&tagName, &tagId); err != nil {
				return 0, err
			}
			ptPlaceholders = append(ptPlaceholders, "(?, ?)")
			ptValues = append(ptValues, postID, tagId)
		}

		if len(ptValues) > 0 {
			insertPTStmt := fmt.Sprintf(
				"INSERT IGNORE INTO post_tags (post_id, tag_id) VALUES %s",
				strings.Join(ptPlaceholders, ","),
			)
			if _, err := tx.Exec(insertPTStmt, ptValues...); err != nil {
				return 0, err
			}
		}
	}
	// Commit the Transaction
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(postID), nil
}

func (m *ArticlesModel) Get(id int) (Article, error) {
	return Article{}, nil
}

func (m *ArticlesModel) Latest() ([]Article, error) {
	return nil, nil
}
