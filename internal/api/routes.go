package api

import (
	"github.com/gin-gonic/gin"
	"github.com/sammyklan3/zeno/internal/api/handlers"
	"github.com/sammyklan3/zeno/internal/db"
)


func RegisterRoutes(r *gin.Engine, repos *db.Repositories) {
	v1 := r.Group("/api/v1")
	{
		handlers := handlers.New(repos)

		v1.POST("/payments/initiate", handlers.InitiatePayment)
		// v1.POST("/webhook", handlers.WebhookReceiver)
	}
}