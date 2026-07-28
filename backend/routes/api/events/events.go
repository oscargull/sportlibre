package events

import (
	"backend/extract"
	"backend/extract/rojadirecta"

	"github.com/gin-gonic/gin"
)

func Routes(api *gin.RouterGroup) {
	api.GET("/events/", func(c *gin.Context) {
		events, err := rojadirecta.GetEvents()
		if err != nil {
			c.JSON(500, extract.FormatMessage(err.Error(), false))
			return
		}
		c.JSON(200, extract.FormatMessage(events, true))
	})
}
