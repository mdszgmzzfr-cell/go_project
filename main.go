package main

import (
	"project/router"

	"project/utils"
)

func main() {
	utils.InitCofig()
	utils.InitMySQL()
	utils.InitRedis()

	r := router.Router()

	r.Run(":8080")
}
