package user

import (
	"net/http"

	"github.com/Wafer233/WaferAI/common/code"
	"github.com/Wafer233/WaferAI/service/user"
	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {

	//1.初始化
	req := new(LoginRequest)
	resp := new(LoginResponse)

	//2.绑定body
	err := c.ShouldBind(req)
	if err != nil {
		c.JSON(http.StatusOK, resp.CodeOf(code.CodeInvalidParams))
		return
	}

	//3.调用service方法
	token, code_ := user.Login(req.Username, req.Password)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, resp.CodeOf(code_))
		return
	}

	//4.成功
	resp.Success()
	resp.Token = token
	c.JSON(http.StatusOK, resp)
}

func Register(c *gin.Context) {
	//1.初始化
	req := new(RegisterRequest)
	resp := new(RegisterResponse)

	//2.绑定body
	err := c.ShouldBind(req)
	if err != nil {
		c.JSON(http.StatusOK, resp.CodeOf(code.CodeInvalidParams))
		return
	}

	//3.调用service方法
	token, code_ := user.Register(req.Email, req.Password, req.Captcha)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, resp.CodeOf(code_))
		return
	}

	//4.成功
	resp.Success()
	resp.Token = token
	c.JSON(http.StatusOK, resp)
}

func HandleCaptcha(c *gin.Context) {
	//1.初始化
	req := new(CaptchaRequest)
	resp := new(CaptchaResponse)

	//2.绑定body
	err := c.ShouldBind(req)
	if err != nil {
		c.JSON(http.StatusOK, resp.CodeOf(code.CodeInvalidParams))
		return
	}

	//3.调用svc方法
	code_ := user.SendCaptcha(req.Email)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, resp.CodeOf(code_))
		return
	}

	//4.成功
	resp.Success()
	c.JSON(http.StatusOK, resp)
}
