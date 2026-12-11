package cinego

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static/index.html static/app.js static/styles.css
var frontendFiles embed.FS

// FrontendHandler serves the demo UI from the compiled binary.
func FrontendHandler() http.Handler {
	files, err := fs.Sub(frontendFiles, "static")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(files))
}
