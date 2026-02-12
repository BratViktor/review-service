package postgres

import (
	"database/sql"
	"fmt"
)

func New(host, port, user, password, dbname, sslomode string) (*sql.DB, error) {
	dsn := fmt.Sprintf("postgres://host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslomode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
