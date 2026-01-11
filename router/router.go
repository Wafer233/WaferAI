package router

import "github.com/gin-gonic/gin"

func InitRouter() *gin.Engine {

	r := gin.Default()

	api := r.Group("api/v1")

	{
		UserRouter(api.Group("user"))
	}

	return r
}
