package api

import (
	"feed/internal/handler"
	"feed/internal/service"
	"feed/internal/store"
	"github.com/gin-gonic/gin"
)

func LoadRouter(db store.Storage) *gin.Engine {
	router := gin.Default()

	authSvc := service.ExportAuthService(db)
	postSvc := service.ExportPostService(db)
	commentSvc := service.ExportCommentService(db)
	userSvc := service.ExportUserService(db)

	v1 := router.Group("/v1")
	{
		v1.GET("/health", healthCheckHandler)
		authGroup := v1.Group("/auth")
		handler.AuthHandler(authSvc).RegisterRoutes(authGroup)


		postGroup := v1.Group("/posts")
		handler.PostHandler(postSvc).RegisterRoutes(postGroup)

		commentGroup := v1.Group("/comments")
		handler.CommentHandler(commentSvc).RegisterRoutes(commentGroup)

		userGroup := v1.Group("/users")
		handler.UserHandler(userSvc).RegisterRoutes(userGroup)

	}

	return router
}
