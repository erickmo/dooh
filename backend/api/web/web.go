// Package web holds the built client dashboard (admin/), the developer console (console/) the screen player (player/) and the public website (site/).
package web

import (
	"embed"
	"io/fs"
)

//go:embed admin
var adminFiles embed.FS

//go:embed console
var consoleFiles embed.FS

//go:embed site
var siteFiles embed.FS

//go:embed player
var playerFiles embed.FS

func AdminFS() fs.FS {
	sub, _ := fs.Sub(adminFiles, "admin")
	return sub
}

func ConsoleFS() fs.FS {
	sub, _ := fs.Sub(consoleFiles, "console")
	return sub
}

func PlayerFS() fs.FS {
	sub, _ := fs.Sub(playerFiles, "player")
	return sub
}

func SiteFS() fs.FS {
	sub, _ := fs.Sub(siteFiles, "site")
	return sub
}
