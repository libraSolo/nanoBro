package main

import (
	"bro/internal/game"
	"bro/internal/web"
	"bro/pkg/config"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/urfave/cli"
	"os"
	"sync"
	"time"
)

func main() {
	app := cli.NewApp()

	// base application info
	app.Name = "bro Server "
	app.Author = "libra"
	app.Version = "0.0.1"
	app.Copyright = "server demo"
	app.Usage = "server demo"

	// flags
	app.Flags = []cli.Flag{
		cli.StringFlag{
			Name:  "config, c",
			Value: "./configs/config.toml",
			Usage: "load configuration from `FILE`",
		},
		cli.BoolFlag{
			Name:  "cpuprofile",
			Usage: "enable cpu profile",
		},
	}

	app.Action = serve
	app.Run(os.Args)
}

func serve(c *cli.Context) error {
	// 读取配置
	viper.SetConfigType("toml")
	viper.SetConfigFile(c.String("config"))
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("无法读取配置文件: %v", err)
	}
	// log 等级
	log.SetFormatter(&log.TextFormatter{})
	if viper.GetBool("core.debug") {
		log.SetLevel(log.DebugLevel)
	} else {
		// 创建日志文件
		logFileName := time.Now().Format("20060102") + ".log"
		file, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Fatalf("无法创建日志文件: %v", err)
		}
		defer file.Close()

		// 设置日志输出
		log.SetOutput(file)
	}

	// 读取配置文件
	config.InitLoadCfg(viper.GetString("config.addr"))

	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		game.Startup()
	}() // 开启游戏服

	go func() {
		defer wg.Done()
		web.Startup()
	}() // 开启web服务器

	// 示例日志
	log.Info("server 启动, 日志系统启动")

	wg.Wait()

	log.Info("server 关闭, ")

	return nil
}
