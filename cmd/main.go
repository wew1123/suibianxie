package main

import (
	"log"
	"suibianxie/internal/router"
	"suibianxie/utils"
)

func main() {
	utils.InitLog()
	log.Print("这是普通日志")
	log.Println("这是带换行的普通日志")
	router.InitRouterAndServe()

}
