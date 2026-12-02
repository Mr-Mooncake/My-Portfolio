package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql" // registers the "libsql" driver
)

// openViewsDB opens the Turso database that stores view counts, so they
// survive on hosts that wipe local files on every restart (like Render's
// free tier). dbURL looks like libsql://<name>-<org>.turso.io.
//
// When dbURL is empty, view counts stay in the local SQLite file instead,
// which is what you want when running the site on your own machine.
func openViewsDB(local *sql.DB, dbURL, authToken string) (*sql.DB, error) {
	if dbURL == "" {
		return local, nil
	}
	u, err := url.Parse(dbURL)
	if err != nil {
		return nil, fmt.Errorf("TURSO_DATABASE_URL: %w", err)
	}
	if authToken != "" {
		q := u.Query()
		q.Set("authToken", authToken)
		u.RawQuery = q.Encode()
	}
	db, err := sql.Open("libsql", u.String())
	if err != nil {
		return nil, fmt.Errorf("open Turso: %w", hideToken(err, authToken))
	}
	// Creates page_views the first time; does nothing after that.
	if _, err := db.Exec(dataSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create views table in Turso (check TURSO_DATABASE_URL and TURSO_AUTH_TOKEN): %w",
			hideToken(err, authToken))
	}
	return db, nil
}

// hideToken removes the auth token from an error message, in case the driver
// included the connection URL in it, so the token never ends up in the logs.
func hideToken(err error, token string) error {
	if token == "" || !strings.Contains(err.Error(), token) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), token, "<redacted>"))
}
