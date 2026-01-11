package config

import (
	"log"

	"github.com/BurntSushi/toml"
)

type EmailConfig struct {
	Authcode string `toml:"authcode"`
	Email    string `toml:"email" `
}

type MySQLConfig struct {
	MySQLPort         string `toml:"port"`
	MySQLHost         string `toml:"host"`
	MySQLUser         string `toml:"user"`
	MySQLPassword     string `toml:"password"`
	MySQLDatabaseName string `toml:"databaseName"`
	MySQLCharset      string `toml:"charset"`
}

type RedisConfig struct {
	RedisPort     int    `toml:"port"`
	RedisDb       int    `toml:"db"`
	RedisHost     string `toml:"host"`
	RedisPassword string `toml:"password"`
}

type RedisKeyConfig struct {
	CaptchaPrefix   string
	IndexName       string
	IndexNamePrefix string
}

var DefaultRedisKeyConfig = RedisKeyConfig{
	CaptchaPrefix:   "captcha:%s",
	IndexName:       "rag_docs:%s:idx",
	IndexNamePrefix: "rag_docs:%s:",
}

type JWTConfig struct {
	JWTExpireDuration int    `toml:"expire_duration"`
	JWTIssuer         string `toml:"issuer"`
	JWTSubject        string `toml:"subject"`
	JWTKey            string `toml:"key"`
}
type APPConfig struct {
	Port    int    `toml:"port"`
	AppName string `toml:"appName"`
	Host    string `toml:"host"`
}

type Config struct {
	MySQLConfig `toml:"mysqlConfig"`
	JWTConfig   `toml:"jwtConfig"`
	RedisConfig `toml:"redisConfig"`
	EmailConfig `toml:"emailConfig"`
	APPConfig   `toml:"appConfig"`
}

var config *Config

func InitConfig() error {
	_, err := toml.DecodeFile("config/config.toml", config)
	if err != nil {
		log.Fatal(err.Error())
		return err
	}
	return nil
}

func GetConfig() *Config {
	if config == nil {
		config = new(Config)
		_ = InitConfig()
	}
	return config
}
