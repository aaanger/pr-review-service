package routes

import (
	"github.com/aaanger/pr-review-service/internal/handler"
	"github.com/aaanger/pr-review-service/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine, userHandler *handler.UserHandler, teamHandler *handler.TeamHandler, prHandler *handler.PRHandler, userToken string) {
	admin := r.Group("/users", middleware.AdminIdentity(userToken))
	{
		admin.POST("/setIsActive", userHandler.SetIsActive)
	}
	users := r.Group("/users", middleware.UserOrAdminIdentity(userToken))
	{
		users.GET("/getReview", userHandler.GetReviews)
	}

	team := r.Group("/team")
	{
		team.POST("/add", teamHandler.AddTeam)
		team.GET("/get", teamHandler.GetTeam)
	}

	pr := r.Group("/pullRequest", middleware.AdminIdentity(userToken))
	{
		pr.POST("/create", prHandler.Create)
		pr.POST("/merge", prHandler.Merge)
		pr.POST("/reassign", prHandler.Reassign)
	}
}
