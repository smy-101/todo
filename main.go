// Command todo is the desktop app: a mygo native-UI window over the core and
// SQLite store.
package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
	"todo/store"
	appui "todo/ui"
)

func main() {
	dir, err := dataDir()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "todo.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	svc, err := core.New(core.Deps{
		Store: st,
		Now:   time.Now,
	})
	if err != nil {
		log.Fatal(err)
	}
	app, err := appui.NewApp(svc)
	if err != nil {
		log.Fatal(err)
	}

	mygo.App.SetName("Todo")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Todo",
			Width:     1060,
			Height:    720,
			MinWidth:  760,
			MinHeight: 480,
			Content:   mui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// dataDir is the local data directory: %LOCALAPPDATA%\todo on Windows,
// ~/.cache/todo elsewhere. It never sits in a cloud-synced folder.
func dataDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "todo"), nil
}
