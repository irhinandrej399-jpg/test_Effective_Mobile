package migrations

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	logger "test/pkg/loger"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(databaseURL string) error {
	m, err := migrate.New(
		"file://migrations",
		databaseURL,
	)
	if err != nil {
		return err
	}
	defer m.Close()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Log.Info("No new migrations to apply")
	} else {
		logger.Log.Info("Migrations applied successfully")
	}

	return nil
}

func RollbackMigrations(databaseURL string) error {
	m, err := migrate.New(
		"file:///app/migrations",
		databaseURL,
	)
	if err != nil {
		return err
	}
	defer m.Close()

	err = m.Down()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	log.Println("Migrations rolled back successfully")
	return nil
}
func meet(meetings [][]int) [][]int {
	for i := 1; i < len(meetings); i++ {
		if meetings[i][0] < meetings[i-1][1] {

		}
	}
	return meetings
}
func workers(count int, urls []string) {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for _, url := range urls {
			ch <- url
		}
	}()
	wg := &sync.WaitGroup{}
	resch := make(chan *http.Response)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range ch {
				res, err := http.Get(url)
				if err != nil {
					return
				}
				resch <- res
			}
		}()
	}
	go func() {
		wg.Wait()
		close(resch)
	}()
	for v := range resch {
		fmt.Println(v.Body)
		v.Body.Close()
	}
}
