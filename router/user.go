package router

import (
	"github.com/Wafer233/WaferAI/handler/user"
	"github.com/gin-gonic/gin"
)

func UserRouter(r *gin.RouterGroup) {

	r.POST("/register", user.Register)
	r.POST("/login", user.Login)
	r.POST("/captcha", user.HandleCaptcha)
}
