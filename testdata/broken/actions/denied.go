package actions

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

// DenyEverything calls everything that a test can't control.
func DenyEverything(ctx context.Context) error {
	started := time.Now()
	time.Sleep(time.Second)
	clock := time.Now
	fmt.Println(time.Since(started), clock())
	println(os.Getenv("APP_KEY"))

	if _, err := http.Get("https://example.com"); err != nil {
		log.Fatal(err)
	}
	if err := exec.CommandContext(context.Background(), "ls").Run(); err != nil {
		panic(err)
	}
	_, _ = sql.Open("postgres", "")
	os.Exit(1)

	return nil
}
