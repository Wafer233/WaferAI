package user

import (
	"github.com/Wafer233/WaferAI/common/code"
	"github.com/Wafer233/WaferAI/common/email"
	"github.com/Wafer233/WaferAI/common/redis"
	"github.com/Wafer233/WaferAI/model"
	"github.com/Wafer233/WaferAI/repository/user"
	"github.com/Wafer233/WaferAI/utils"
	"github.com/Wafer233/WaferAI/utils/myjwt"
)

func Login(username, password string) (string, code.Code) {
	var user_ *model.User
	var ok bool
	//1.判断用户是否存在
	if user_, ok = user.IsExistUser(username); !ok {
		return "", code.CodeUserNotExist
	}
	//2.判断账号密码是否正确
	if user_.Password != utils.MD5(password) {
		return "", code.CodeInvalidPassword
	}
	//3.返回token
	token, err := myjwt.GenerateToken(user_.ID, user_.Username)
	if err != nil {
		return "", code.CodeServerBusy
	}
	return token, code.CodeSuccess
}

func Register(email_, password, captcha string) (string, code.Code) {
	var user_ *model.User
	var ok bool

	//1.判断用户是否存在
	if _, ok = user.IsExistUser(email_); ok {
		return "", code.CodeUserExist
	}
	//2.验证redis中的验证码
	if ok, _ = redis.CheckCaptchaForEmail(email_, captcha); !ok {
		return "", code.CodeInvalidCaptcha
	}

	//3.生成11位账号
	username := utils.GetRandomNumbers(11)

	//4.注册到数据库中
	if user_, ok = user.Register(username, email_, password); !ok {
		return "", code.CodeServerBusy
	}
	//5.将账号发送至邮箱中
	err := email.SendCaptcha(email_, username, user.UserNameMsg)
	if err != nil {
		return "", code.CodeServerBusy
	}
	//6.生成token
	token, err := myjwt.GenerateToken(user_.ID, user_.Username)
	if err != nil {
		return "", code.CodeServerBusy
	}
	return token, code.CodeSuccess
}

func SendCaptcha(email_ string) code.Code {
	//1.生成验证码
	send := utils.GetRandomNumbers(6)
	//2.存在redis里
	if err := redis.SetCaptchaForEmail(email_, send); err != nil {
		return code.CodeServerBusy
	}
	//3.发送到邮箱里
	if err := email.SendCaptcha(email_, send, email.CodeMsg); err != nil {
		return code.CodeServerBusy
	}
	return code.CodeSuccess
}
