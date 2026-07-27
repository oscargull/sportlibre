package events

import (
	"github.com/gin-gonic/gin"
)

func Routes(api *gin.RouterGroup) {
	api.GET("/events/", func(c *gin.Context) {
		c.JSON(200, "hello from backend")
	})
}
