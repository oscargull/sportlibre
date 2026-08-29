package routes

import (
	"backend/routes/api/events"
	"backend/routes/api/streams"

	"github.com/gin-gonic/gin"
)

func SetRoutes(router *gin.Engine) {
	api := router.Group("/api")
	events.Routes(api)
	streams.Routes(api)
}
