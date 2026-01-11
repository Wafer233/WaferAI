package user

import (
	"context"
	"errors"

	"github.com/Wafer233/WaferAI/common/mysql"
	"github.com/Wafer233/WaferAI/model"
	"github.com/Wafer233/WaferAI/utils"
	"gorm.io/gorm"
)

const CodeMsg = "WaferAI的验证码如下(验证码2分钟内有效): "
const UserNameMsg = "WaferAI的账号如下, 请保留好, 使用账号登陆: "

var ctx = context.Background()

func IsExistUser(username string) (*model.User, bool) {
	user := new(model.User)
	err := mysql.DB.Where("username = ?", username).First(user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) || user == nil {
		return nil, false
	}
	return user, true
}

func Register(username, email, password string) (*model.User, bool) {
	user := &model.User{
		Username: username,
		Name:     username,
		Email:    email,
		Password: utils.MD5(password),
	}

	err := mysql.DB.Create(user).Error
	if err != nil {
		return nil, false
	}
	return user, true
}
