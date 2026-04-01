package server

import (
	"embed"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webFiles embed.FS

func (h *RouteHandler) registerWebRoutes(router *gin.Engine) {
	router.GET("/", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/index.html", "text/html; charset=utf-8")
	})
	router.GET("/styles.css", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/styles.css", "text/css; charset=utf-8")
	})
	router.GET("/app.js", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/app.js", "application/javascript; charset=utf-8")
	})
}

func serveEmbeddedFile(c *gin.Context, fileName string, contentType string) {
	content, err := webFiles.ReadFile(fileName)
	if err != nil {
		c.Status(500)
		return
	}

	c.Data(200, contentType, content)
}

func (h *LabHandler) registerWebRoutes(router *gin.Engine) {
	router.GET("/", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/lab.html", "text/html; charset=utf-8")
	})
	router.GET("/lab.css", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/lab.css", "text/css; charset=utf-8")
	})
	router.GET("/lab.js", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/lab.js", "application/javascript; charset=utf-8")
	})
	router.GET("/attack", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/attack.html", "text/html; charset=utf-8")
	})
	router.GET("/attack.js", func(c *gin.Context) {
		serveEmbeddedFile(c, "web/attack.js", "application/javascript; charset=utf-8")
	})
}
