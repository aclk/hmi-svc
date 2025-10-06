package websocket

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// 发送消息的超时时间
	writeWait = 10 * time.Second

	// 等待下一个pong消息的超时时间
	pongWait = 60 * time.Second

	// 发送ping的间隔时间，必须小于pongWait
	pingPeriod = (pongWait * 9) / 10

	// 最大消息大小
	maxMessageSize = 512
)

// readPump 从WebSocket连接中读取消息
func (c *Client) readPump(hub *Hub) {
	defer func() {
		hub.unregister <- c
		if err := c.conn.Close(); err != nil {
			log.Printf("WebSocket连接关闭失败: %v", err)
		}
	}()

	// 设置消息大小限制
	c.conn.SetReadLimit(maxMessageSize)

	// 设置读取超时
	c.conn.SetReadDeadline(time.Now().Add(pongWait))

	// 设置pong处理器
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		// 读取消息
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket意外关闭错误: %v", err)
			}
			break
		}

		// 处理收到的消息（如果需要）
		log.Printf("收到来自客户端 %s 的消息: %s", c.id, message)

		// 这里可以处理客户端发送的指令
		// handleClientMessage(c, message)
	}
}

// writePump 向WebSocket连接写入消息
func (c *Client) writePump(hub *Hub) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		if err := c.conn.Close(); err != nil {
			log.Printf("WebSocket连接关闭失败: %v", err)
		}
	}()

	for {
		select {
		case message, ok := <-c.send:
			// 设置写入超时
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				// Hub关闭了发送通道
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// 获取下一个writer
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}

			// 写入消息
			w.Write(message)

			// 添加队列中的其他消息到当前消息
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			// 发送ping消息
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// SendMessage 向客户端发送消息
func (c *Client) SendMessage(message []byte) error {
	select {
	case c.send <- message:
		return nil
	default:
		// 发送缓冲区已满
		return websocket.ErrCloseSent
	}
}