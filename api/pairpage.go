package api

import (
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed pairpage/*
var pairPage embed.FS

// RegisterPairPage serves the page a phone camera opens after scanning a QR
// code. The one-time code stays in the URL fragment, which browsers never send
// to the server.
func RegisterPairPage(r gin.IRoutes) {
	for path, contentType := range map[string]string{
		"/pair": "text/html; charset=utf-8", "/pair.css": "text/css; charset=utf-8", "/pair.js": "text/javascript; charset=utf-8",
	} {
		file := "pairpage" + path
		if path == "/pair" {
			file += ".html"
		}
		body, err := pairPage.ReadFile(file)
		if err != nil {
			panic(err)
		}
		r.GET(path, func(ctx *gin.Context) {
			ctx.Header("Cache-Control", "no-store")
			ctx.Header("Referrer-Policy", "no-referrer")
			ctx.Data(http.StatusOK, contentType, body)
		})
	}
}
