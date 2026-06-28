package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/BeeCodingAI/triana-api/config"
	"github.com/BeeCodingAI/triana-api/router"
)

var app *gin.Engine

func init() {
	config.ConnectDatabase()
	app = router.SetupRouter()
}

// Handler is the main entry point for Vercel
func Handler(w http.ResponseWriter, r *http.Request) {
	app.ServeHTTP(w, r)
}
