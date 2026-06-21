package router

import (
	"grain-dryer-backend/internal/handlers"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(config))

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		dryers := api.Group("/dryers")
		{
			dryers.GET("", handlers.GetDryers)
			dryers.GET("/:id", handlers.GetDryer)
			dryers.POST("", handlers.CreateDryer)
			dryers.PUT("/:id", handlers.UpdateDryer)
			dryers.DELETE("/:id", handlers.DeleteDryer)
		}

		records := api.Group("/records")
		{
			records.GET("", handlers.GetRecords)
			records.GET("/:id", handlers.GetRecord)
			records.POST("", handlers.CreateRecord)
			records.PUT("/:id", handlers.UpdateRecord)
			records.DELETE("/:id", handlers.DeleteRecord)
		}

		stats := api.Group("/statistics")
		{
			stats.GET("", handlers.GetStatistics)
			stats.GET("/summary", handlers.GetSummary)
		}
	}

	return r
}
