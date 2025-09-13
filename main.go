package main

import (
    "fmt"
    "mybookstore/initialize"
)

func main() {
    conf := initialize.InitConfig()
    fmt.Println("配置加载成功 ✅")

    initialize.InitDB(conf)
    fmt.Println("数据库初始化成功 ✅")

    initialize.InitRedis(conf)
    fmt.Println("Redis 初始化成功 ✅")

    r := initialize.Routers()
    addr := fmt.Sprintf(":%d", conf.Server.Port)
    r.Run(addr)
}
