package client

import "log"

type Client struct {
}

func New() *Client {
	return &Client{}
}

func (c *Client) Start() error {
	log.Printf("客户端模式启动")
	// TODO: 实现客户端初始化逻辑
	return nil
}
