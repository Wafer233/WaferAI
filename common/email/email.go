package email

import (
	"fmt"

	"github.com/Wafer233/WaferAI/config"
	"gopkg.in/gomail.v2"
)

const CodeMsg = "WaferAI的验证码如下(验证码2分钟内有效): "
const UserNameMsg = "WaferAI的账号如下, 请保留好, 使用账号登陆: "

func SendCaptcha(email, code, msg string) error {
	//初始化
	m := gomail.NewMessage()
	// 发件人
	m.SetHeader("From", config.GetConfig().EmailConfig.Email)
	// 收件人
	m.SetHeader("To", email)
	// 主题
	m.SetHeader("Subject", "来自WaferAI的信息")
	// 正文内容（纯文本形式，也可以用 text/html）
	m.SetBody("text/plain", msg+" "+code)

	// 配置 SMTP 服务器和授权码,587：是 SMTP 的明文/STARTTLS 端口号
	d := gomail.NewDialer("smtp.qq.com", 587,
		config.GetConfig().EmailConfig.Email,
		config.GetConfig().EmailConfig.Authcode)

	// 发送邮件
	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("DialAndSend err %v:\n", err)
		return err
	}

	fmt.Printf("send mail success\n")
	return nil

}
