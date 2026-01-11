package main

import (
	"log"
	"strconv"

	"github.com/Wafer233/WaferAI/common/mysql"
	"github.com/Wafer233/WaferAI/common/redis"
	"github.com/Wafer233/WaferAI/config"
	"github.com/Wafer233/WaferAI/router"
)

func StartServer(addr string, port int) error {
	r := router.InitRouter()

	err := r.Run(addr + ":" + strconv.Itoa(port))
	return err
}

func main() {
	//初始化config
	conf := config.GetConfig()
	host := conf.APPConfig.Host
	port := conf.APPConfig.Port

	//初始化mysql
	if err := mysql.InitMysql(); err != nil {
		log.Println("InitMysql error , " + err.Error())
		return
	}

	//初始化redis
	redis.InitRedis()
	log.Println("redis init success  ")

	//启动http服务
	err := StartServer(host, port) // 启动 HTTP 服务
	if err != nil {
		panic(err)
	}
}
