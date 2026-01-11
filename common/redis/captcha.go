package redis

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wafer233/WaferAI/config"
	"github.com/redis/go-redis/v9"
)

func GenerateCaptcha(email string) string {
	return fmt.Sprintf(config.DefaultRedisKeyConfig.CaptchaPrefix, email)
}

func SetCaptchaForEmail(email string, captcha string) error {
	//1.生成key
	key := GenerateCaptcha(email)
	//2.set验证码
	ttl := 2 * time.Minute
	return Rdb.Set(ctx, key, captcha, ttl).Err()
}

func CheckCaptchaForEmail(email, input string) (bool, error) {
	//1.生成key: captcha:xxxxx@gmail.com
	key := GenerateCaptcha(email)
	//2.查key
	store, err := Rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, err
	}
	//3.判断是否EqualFold,验证成功后删除
	if strings.EqualFold(store, input) {
		err = Rdb.Del(ctx, key).Err()
		if err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}
