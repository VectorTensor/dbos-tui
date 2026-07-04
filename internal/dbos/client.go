package dbosClient

import (
	"context"
	"dbos-cli/internal/config"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

var (
	instance *dbos.DBOSContext
	once     sync.Once
	initErr  error
)

func getPostgresDatabaseUrl() (string, error) {
	host := config.Cfg("POSTGRES_HOST", "")
	port := config.Cfg("POSTGRES_PORT", "")
	username := config.Cfg("POSTGRES_USERNAME", "")
	password := config.Cfg("POSTGRES_PASSWORD", "")
	encodedPassword := url.QueryEscape(password)
	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/postgres?sslmode=disable", username, encodedPassword, host, port)
	fmt.Printf("%s",databaseURL)
	return databaseURL, nil
}

// Get returns the shared DBOS context, initializing it once on first call.
func Get() (*dbos.DBOSContext, error) {
	once.Do(func() {
		dbURL, err := getPostgresDatabaseUrl()
		if err != nil {
			initErr = fmt.Errorf("error getting postgres url: %w", err)
			return
		}
		ctx, err := dbos.NewDBOSContext(context.Background(), dbos.Config{
			AppName:     config.Cfg("DBOS_APP_NAME", "dbos-cli"),
			DatabaseURL: dbURL,
		})
		if err != nil {
			initErr = fmt.Errorf("error creating dbos context: %w", err)
			return
		}
		if err := dbos.Launch(ctx); err != nil {
			initErr = fmt.Errorf("error launching dbos: %w", err)
			return
		}
		instance = &ctx
	})
	return instance, initErr
}

// Shutdown gracefully shuts down the DBOS context.
func Shutdown() {
	if instance != nil {
		dbos.Shutdown(*instance, 30*time.Second)
	}
}
