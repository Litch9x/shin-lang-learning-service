package router

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/shin-lang/learning-service/internal/config"
	"github.com/shin-lang/learning-service/internal/handler"
	"github.com/shin-lang/learning-service/internal/middleware"
	"gorm.io/gorm"
)

func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	bundle, err := middleware.NewBundle("./i18n")
	if err != nil {
		log.Fatalf("i18n bundle: %v", err)
	}

	vocabH := handler.NewVocabulary(db)

	r := gin.Default()
	r.Use(middleware.I18n(bundle))

	r.GET("/healthz", handler.Health)

	// Serve OpenAPI spec + Swagger UI (static)
	r.GET("/swagger/learning/openapi.yaml", func(c *gin.Context) {
		path := filepath.Join("docs", "openapi.yaml")
		data, err := os.ReadFile(path)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, "application/yaml", data)
	})
	r.GET("/swagger/learning", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", swaggerHTML("learning"))
	})

	api := r.Group("/api/v1")
	api.Use(middleware.RequireAuth(cfg.JWTSecret))
	{
		api.GET("/vocabulary", vocabH.List)
		api.GET("/vocabulary/:id", vocabH.Get)
		api.POST("/vocabulary", vocabH.Create)
		api.PUT("/vocabulary/:id", vocabH.Update)
		api.DELETE("/vocabulary/:id", vocabH.Delete)
	}
	return r
}

func swaggerHTML(service string) []byte {
	return []byte(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>` + service + ` API docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => SwaggerUIBundle({
      url: "/swagger/` + service + `/openapi.yaml",
      dom_id: "#swagger-ui"
    });
  </script>
</body>
</html>`)
}
