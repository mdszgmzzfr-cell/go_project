package models

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"

	"github.com/fatih/set"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
)

// 消息体
type Message struct {
	gorm.Model
	FromId   int64  //发送者
	TargetId int64  //接收者
	Type     int    //消息类型 1群聊 2私聊 3广播
	Media    int    //媒体类型 1文字 图片 语音 视频 5文件
	Content  string //内容
	Pic      string
	Url      string
	Desc     string
	Amount   uint
}

func (table *Message) TableName() string {
	return "messages"
}

type Node struct {
	Conn      *websocket.Conn
	DataQueue chan []byte
	GroupSet  set.Interface
}

// 映射关系
var ClientMap map[int64]*Node = make(map[int64]*Node)

// 读写锁
var rwLocker sync.RWMutex

// 需要：发送ID，接受ID，消息内容,消息类型，媒体类型
func Chat(writer http.ResponseWriter, request *http.Request) {
	//校验token
	// token := query.Get("token")
	query := request.URL.Query()
	ID := query.Get("userID")
	userID, _ := strconv.ParseInt(ID, 10, 64)
	targetID, _ := strconv.ParseInt(query.Get("targetID"), 10, 64)
	// msgType := query.Get("type")
	// mediaType := query.Get("mediaType")
	// context := query.Get("context")
	isValida := true
	conn, err := (&websocket.Upgrader{

		CheckOrigin: func(r *http.Request) bool {
			return isValida
		},
	}).Upgrade(writer, request, nil)
	if err != nil {
		fmt.Println("websocket err:", err)
		return
	}

	// 2.获取conn
	node := &Node{
		Conn:      conn,
		DataQueue: make(chan []byte, 50),
		GroupSet:  set.New(set.ThreadSafe),
	}

	//3.用户关系

	// 4.userid 跟 node绑定 并加锁
	rwLocker.Lock()
	ClientMap[userID] = node
	rwLocker.Unlock()

	// 5.完成发送逻辑
	go sendProc(node)

	// 6.完成接受逻辑
	go recvProc(node)

	sendToOne(targetID, []byte("hello world"))

}

func sendProc(node *Node) {
	for {
		select {
		case data := <-node.DataQueue:
			fmt.Println("sendProc >>> msg:", string(data))
			err := node.Conn.WriteMessage(websocket.TextMessage, data)
			if err != nil {
				fmt.Println("write message error:", err)
				return
			}
		}
	}
}

func recvProc(node *Node) {
	for {
		_, data, err := node.Conn.ReadMessage()
		if err != nil {
			fmt.Println("read message error:", err)
			return
		}
		broadcast(data)
		fmt.Println("recv data:", string(data))
	}
}

var udpsendChan chan []byte = make(chan []byte, 1024)

func broadcast(data []byte) {
	udpsendChan <- data
}

func init() {
	go udpSendProc()
	go udpRecvProc()
	fmt.Println("init goroute")

}

// 完成udp数据发生协程
func udpSendProc() {
	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 3000,
	})
	defer conn.Close()
	if err != nil {
		fmt.Println("udp send dial err:", err)
		return
	}

	for {
		select {
		case data := <-udpsendChan:
			fmt.Println("udp send data:", string(data))
			_, err := conn.Write(data)
			if err != nil {
				fmt.Println("udp send write err:", err)
				return
			}
		}
	}
}

// 完成udp数据接受协程
func udpRecvProc() {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 3000})
	defer conn.Close()
	if err != nil {
		fmt.Println("udp recv listen err:", err)
		return
	}
	for {
		var buf [512]byte
		n, err := conn.Read(buf[0:])
		if err != nil {
			fmt.Println("udp recv read err:", err)
			return
		}
		fmt.Println("udp recv data:", string(buf[0:n]))
		dispatch(buf[0:n])
	}
}

// 后端调度逻辑处理
func dispatch(data []byte) {
	msg := Message{}
	err := json.Unmarshal(data, &msg)
	if err != nil {
		fmt.Println("dispatch unmarshal err:", err)
		return
	}
	switch msg.Type {
	case 1:
		fmt.Println("dispatch to one:", string(data))
		sendToOne(msg.TargetId, data)
	// case 2:
	// 	sendToGroup(msg.TargetId, data)
	// case 3:
	// 	sendToAll(data)
	default:
		fmt.Println("dispatch err: unknown msg type", msg.Type)
	}
}
func sendToOne(targetId int64, data []byte) {
	fmt.Println("sendToOne >>> targetId:", targetId, " msg:", string(data))
	rwLocker.RLock()
	node, ok := ClientMap[targetId]
	rwLocker.RUnlock()
	if ok {
		node.DataQueue <- data
	}
}
