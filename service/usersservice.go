package service

import (
	"fmt"
	"math/rand"
	"net/http"
	"project/models"
	"project/utils"
	"strconv"
	"time"

	"github.com/asaskevich/govalidator"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// GetUserList
// @Summary 所有用户列表
// @Tags User
// @Success 200 {string} json{"code","message","data"}
// @Router /user/getUserList [get]
func GetUserList(c *gin.Context) {
	data := models.GetUserList()

	c.JSON(http.StatusOK, gin.H{
		"code":    0, //0success -1 fault
		"message": "去你妈的,你看吧",
		"data":    data,
	})
}

// FindUserByNameAndPwd
// @Summary 所有用户
// @Tags User
// @param name query string false "用户名"
// @param password query string false "密码"
// @Success 200 {string} json{"code","message","data"}
// @Router /user/FindUserByNameAndPwd [post]
func FindUserByNameAndPwd(c *gin.Context) {
	data := models.UserBasic{}
	// name := c.Query("name")
	// password := c.Query("password")
	name := c.Request.FormValue("name")
	password := c.Request.FormValue("password")

	// 【关键修改 1】结构体加上 form 标签
	// 这样无论前端传 json 还是 form 表单，都能对上号
	// type LoginPayload struct {
	// 	Name     string `form:"name" json:"name"`
	// 	Password string `form:"password" json:"password"`
	// }

	// var payload LoginPayload

	// // 【关键修改 2】把 ShouldBindJSON 改为 ShouldBind
	// // ShouldBind 会自动根据 Content-Type 头来决定是用 JSON 解析还是 Form 解析
	// if err := c.ShouldBind(&payload); err != nil {
	// 	// 打印具体错误到控制台，方便你看原因
	// 	fmt.Println("绑定错误:", err.Error())
	// 	c.JSON(http.StatusBadRequest, gin.H{
	// 		"code":    -1,
	// 		"message": "数据格式不对",
	// 		"error":   err.Error(), // 把错误返给前端看看
	// 	})
	// 	return
	// }

	// name := payload.Name
	// password := payload.Password

	// // 调试打印：看看这次收到没
	// fmt.Println("后端成功接收 -> Name:", name, " Password:", password)

	user := models.FindUserByName(name)
	if user.Name == "" {
		c.JSON(http.StatusOK, gin.H{
			"code":    -1, //0success -1 fault
			"message": "去你妈的,名字输的什么玩意?",
			"data":    data,
		})
		return
	}

	if !(utils.ValidPassword(password, user.Salt, user.PassWord)) {
		c.JSON(http.StatusOK, gin.H{
			"code":    -1, //0success -1 fault
			"message": "去你妈的,密码输的什么玩意?",
			"data":    data,
		})
		return
	}
	pwd := utils.MakePassword(password, user.Salt)

	data = models.FindUserByNameAndPwd(name, pwd)
	c.JSON(http.StatusOK, gin.H{
		"code":    0, //0success -1 fault
		"message": "去你妈的,登录成功了",
		"data":    data,
	})
}

// CreateUser
// @Summary 新增用户
// @Tags User
// @param name query string false "用户名"
// @param password query string false "密码"
// @param repassword query string false "确认密码"
// @Success 200 {string} json{"code","message","data"}
// @Router /user/createUser [get]
func CreateUser(c *gin.Context) {
	user := models.UserBasic{}
	// user.Name = c.Query("name")
	// password := c.Query("password")
	// repassword := c.Query("repassword")
	user.Name = c.Request.FormValue("name")
	password := c.Request.FormValue("password")
	Identity := c.Request.FormValue("Identity")

	salt := fmt.Sprintf("%06d", rand.Int31())
	user.Salt = salt
	data := models.FindUserByName(user.Name)
	if user.Name == "" || password == "" || Identity == "" {
		c.JSON(http.StatusOK, gin.H{
			"code":    -1, //0success -1 fault
			"message": "你妈的,名字和密码不能为空",
			"data":    data,
		})
		return
	}
	if data.Name != "" {
		c.JSON(http.StatusOK, gin.H{
			"code":    -1, //0success -1 fault
			"message": "妈的换个名字,已经有了",
			"data":    data,
		})
		return
	}

	if password != Identity {
		c.JSON(http.StatusOK, gin.H{
			"code":    -1, //0success -1 fault
			"message": "你妈的你脑子不好啊,密码都能输不一致",
			"data":    data,
		})
		return
	}

	user.PassWord = utils.MakePassword(password, salt)
	models.CreateUser(user)
	c.JSON(http.StatusOK, gin.H{
		"code":    0, //0success -1 fault
		"message": "你妈的,脑子可以啊,一次就能把密码输对了",
		"data":    data,
	})

}

// DeleteUser
// @Summary 删除用户
// @Tags User
// @param id query string false "id"
// @Success 200 {string} json{"code","message","data"}
// @Router /user/deleteUser [get]
func DeleteUser(c *gin.Context) {
	user := models.UserBasic{}
	id, _ := strconv.Atoi(c.Query("id"))
	user.ID = uint(id)
	models.DeleteUser(user)
	c.JSON(http.StatusOK, gin.H{
		"code":    0, //0success -1 fault
		"message": "滚吧你",
		"data":    user,
	})

}

// UpdataUser
// @Summary 更新用户
// @Tags User
// @param id formData int false "id"
// @param name formData string false "用户名"
// @param password formData string false "密码"
// @param phone formData string false "phone"
// @param email formData string false "email"
// @Success 200 {string} json{"code","message","data"}
// @Router /user/updataUser [post]
func UpdataUser(c *gin.Context) {
	user := models.UserBasic{}
	id, _ := strconv.Atoi(c.PostForm("id"))
	user.ID = uint(id)
	user.Name = c.PostForm("name")
	user.PassWord = c.PostForm("password")
	user.Phone = c.PostForm("phone")
	user.Email = c.PostForm("email")

	_, err := govalidator.ValidateStruct(user)
	if err != nil {
		fmt.Println("UpdataUser:", err)

		c.JSON(http.StatusOK, gin.H{
			"code":     -1, //0success -1 fault
			"meassage": "你妈的不要乱输好嘛！",
			"data":     user,
		})
	} else {
		models.UpdataUser(user)
		c.JSON(http.StatusOK, gin.H{
			"code":    0, //0success -1 fault
			"message": "好了 滚吧",
			"data":    user,
		})
	}

}

// 防止跨域站点伪造请求
var UpGrade = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func SendMsg(c *gin.Context) {
	ws, err := UpGrade.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Println("Upgrade err:", err)
		return
	}
	defer func(ws *websocket.Conn) {
		err = ws.Close()
		if err != nil {
			fmt.Println("ws close err:", err)
		}
	}(ws)

	MsgHandle(ws, c)
}

func MsgHandle(ws *websocket.Conn, c *gin.Context) {
	for {
		msg, err := utils.Subscribe(c, utils.PublishKey)
		if err != nil {
			fmt.Println("MsgHandle Subscribe err:", err)
			return
		}
		tm := time.Now().Format("2006-01-02 15:04:05")
		m := fmt.Sprintf("[ws][%s]:%s", tm, msg)
		err = ws.WriteMessage(1, []byte(m))
		if err != nil {
			fmt.Println(err)
		}
	}
}

func SendUserMsg(c *gin.Context) {
	models.Chat(c.Writer, c.Request)
}

func SearchFriends(c *gin.Context) {
	ownerId, _ := strconv.Atoi(c.Request.FormValue("userId"))
	user := models.SearchFriend(uint(ownerId))
	// c.JSON(http.StatusOK, gin.H{
	// 	"code":    0, //0success -1 fault
	// 	"message": "妈的 滚吧",
	// 	"data":    user,
	// })

	utils.RespOKList(c.Writer, user, len(user))
}
