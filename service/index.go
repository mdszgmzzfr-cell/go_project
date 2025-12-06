package service

import (
	"fmt"
	"html/template"
	"project/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetIndex
// @Tags 首页
// @Success 200 {string} Helloworld
// @Router /index [get]
func GetIndex(c *gin.Context) {
	ind, err := template.ParseFiles("views/user/index.html", "views/chat/head.html")
	if err != nil {
		panic(err)
	}
	ind.Execute(c.Writer, "index")

	// c.JSON(http.StatusOK, gin.H{
	// 	"message": "去你妈的",
	// })
}

func ToRegister(c *gin.Context) {
	reg, err := template.ParseFiles("views/user/register.html")
	if err != nil {
		panic(err)
	}
	reg.Execute(c.Writer, "register")
}

func ToChat(c *gin.Context) {
	chat, err := template.ParseFiles("views/chat/index.html",
		"views/chat/head.html",
		"views/chat/tabmenu.html",
		"views/chat/concat.html",
		"views/chat/group.html",
		"views/chat/profile.html",
		"views/chat/main.html",
		"views/chat/createcom.html",
		"views/chat/userinfo.html",
		"views/chat/foot.html")
	if err != nil {
		panic(err)
	}

	user := models.UserBasic{}
	userId, _ := strconv.Atoi(c.Query("userId"))
	token := c.Query("token")
	user.ID = uint(userId)
	user.Identity = token
	fmt.Println("ToChat user:", user)
	chat.Execute(c.Writer, user)
}
