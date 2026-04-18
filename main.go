package main

import (
	"bluebell/controller"
	"bluebell/pkg/snowflake"
	"bluebell/router"
	"fmt"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	// 加载配置
	err := setting.Init(); err != nil{
		fmt.Println("load config failed, err:#{err}\n")
		return
	}
	if err := logger.Init(setting.Conf.LogConfig); err != nil {
		fmt.Println("init logger failed, err:#{err}\n")
		return
	}
	if err := mysql.Init(setting.Conf.MySQLConfig); err != nil {
		fmt.Println("init mysql failed, err:#{err}\n")
		return
	}
	defer mysql.Close() // 程序退出关闭数据库连接
	if err := redis.Init(setting.Conf.RedisConfig); err != nil {
		fmt.Println("init redis failed, err:#{err}\n")
		return
	}
	defer redis.Close()

	if err := snowflake.Init(setting.Conf.StartTime, setting.Conf.MachineID); err != nil {
		fmt.Printf("init snowflake failed, err:#{err}\n")
		return
	}
	// 初始化gin框架内置的校验器使用的翻译器
	if err := controller.InitTrans("zh"); err != nil {
		fmt.Printf("init validator trans failed, err:%v\n", err)
		return
	}
	// 注册路由
	r := router.SetupRouter()
	err := r.Run(fmt.Sprintf(":%d", setting.Conf.Port))
	if err != nil {
		fmt.Printf("run server failed, err:#{err}\n")
		return
	}
}
