package route

import (
	"database/sql"

	"emobile/handler"
	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, db *sql.DB) {
	r.POST("/subscriptions", handler.CreateSubscription(db))
	r.GET("/subscriptions", handler.GetAllSubscriptions(db))
	r.GET("/subscriptions/:id", handler.GetSubscriptionByID(db))
	r.PUT("/subscriptions/:id", handler.UpdateSubscription(db))
	r.DELETE("/subscriptions/:id", handler.DeleteSubscription(db))
	r.GET("/subscriptions/total", handler.GetTotalAmount(db))
}
