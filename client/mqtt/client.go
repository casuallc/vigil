/*
Copyright 2025 Vigil Authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package mqtt

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Client 定义MQTT客户端
type Client struct {
	client        mqtt.Client
	Config        *ServerConfig
	mu            sync.Mutex
	ctx           context.Context
	cancel        context.CancelFunc
	producedCount int64 // AI Modified: 记录生产的消息总数
	consumedCount int64 // AI Modified: 记录消费的消息总数
	// lostCount 记录连接丢失次数。MQTT 3.1.1 下 ACL 拒绝发布时，
	// 服务端通常直接断开连接，用它在发布前后对比可检测「假成功」
	lostCount atomic.Int64
}

// NewClient 创建新的MQTT客户端
func NewClient(config *ServerConfig) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		Config: config,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Connect 连接到MQTT服务器
func (c *Client) Connect() error {

	// 创建客户端选项
	opts := mqtt.NewClientOptions()

	// 设置服务器地址
	broker := fmt.Sprintf("tcp://%s:%d", c.Config.Server, c.Config.Port)
	opts.AddBroker(broker)

	// 设置客户端ID
	if c.Config.ClientID != "" {
		opts.SetClientID(c.Config.ClientID)
	} else {
		// 生成默认的客户端ID
		opts.SetClientID(fmt.Sprintf("mqtt-client-%d", time.Now().UnixNano()))
	}

	// 设置认证信息
	if c.Config.User != "" && c.Config.Password != "" {
		opts.SetUsername(c.Config.User)
		opts.SetPassword(c.Config.Password)
	}

	// 设置CleanStart
	opts.SetCleanSession(c.Config.CleanStart)

	// 持久会话（CleanStart=false）下，重连后恢复服务端保存的订阅
	if !c.Config.CleanStart && c.Config.ResumeSubs {
		opts.SetResumeSubs(true)
	}

	// 设置KeepAlive
	if c.Config.KeepAlive > 0 {
		opts.SetKeepAlive(time.Duration(c.Config.KeepAlive) * time.Second)
	} else {
		opts.SetKeepAlive(60 * time.Second)
	}

	// 设置超时时间
	if c.Config.Timeout > 0 {
		opts.SetConnectTimeout(time.Duration(c.Config.Timeout) * time.Second)
	} else {
		opts.SetConnectTimeout(30 * time.Second)
	}

	// 设置遗嘱消息
	if c.Config.WillTopic != "" {
		opts.SetWill(c.Config.WillTopic, c.Config.WillPayload, byte(c.Config.WillQoS), c.Config.WillRetain)
	}

	// 设置连接回调
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		log.Printf("Connected to MQTT server %s:%d", c.Config.Server, c.Config.Port)
	})

	// 设置连接丢失回调
	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		c.lostCount.Add(1)
		log.Printf("Connection to MQTT server lost: %v", err)
	})

	// 创建客户端
	c.client = mqtt.NewClient(opts)

	// 连接服务器
	if token := c.client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT server: %w", token.Error())
	}

	return nil
}

// Close 关闭客户端连接
func (c *Client) Close() {

	c.cancel()
	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(250)
	}
	// AI Modified: 打印消息计数
	log.Printf("MQTT Client Stats - Produced: %d, Consumed: %d", c.producedCount, c.consumedCount)
}

// PublishMessage 发布消息
func (c *Client) PublishMessage(config *PublishConfig) error {

	if c.client == nil || !c.client.IsConnected() {
		return fmt.Errorf("MQTT client is not connected")
	}

	// 设置默认值
	if config.Repeat <= 0 {
		config.Repeat = 1
	}

	if config.Interval <= 0 {
		config.Interval = 1000
	}

	if config.QoS < 0 || config.QoS > 2 {
		config.QoS = 0
	}

	// 记录发布前的连接丢失次数：MQTT 3.1.1 下服务端因 ACL 拒绝发布时
	// 通常直接断开连接（尤其 QoS 0 没有任何回执），用于检测「假成功」
	lostBefore := c.lostCount.Load()

	ticker := time.NewTicker(time.Duration(config.Interval) * time.Millisecond)
	defer ticker.Stop()

	var wg sync.WaitGroup
	var errMu sync.Mutex
	var failCount int64
	var successCount int64
	var firstErr error

	recordErr := func(err error) {
		errMu.Lock()
		failCount++
		if firstErr == nil {
			firstErr = err
		}
		errMu.Unlock()
	}

	for i := 0; i < config.Repeat; i++ {
		if i > 0 {
			select {
			case <-ticker.C:
			case <-c.ctx.Done():
				return nil
			}
		}

		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			token := c.client.Publish(config.Topic, byte(config.QoS), config.Retained, config.Message)
			token.Wait()

			if token.Error() != nil {
				recordErr(token.Error())
				log.Printf("Failed to publish message %d: %v", idx, token.Error())
			} else if !c.client.IsConnected() {
				// 发布期间连接被断开（常见于服务端 ACL 拒绝后主动断开）
				recordErr(fmt.Errorf("connection lost while publishing (the broker may have rejected the message, e.g. ACL denied)"))
				log.Printf("Failed to publish message %d: connection lost during publish (possibly rejected by broker)", idx)
			} else {
				atomic.AddInt64(&successCount, 1)
				if config.PrintLog {
					log.Printf("Message %d published successfully to topic '%s'", idx, config.Topic)
				}
			}
		}(i)
	}

	wg.Wait()

	// QoS 0 发布在写 socket 成功后就返回，服务端随后断开连接的检测存在竞态，
	// 给一个短暂的宽限期再对比连接丢失次数
	if config.QoS == 0 && c.lostCount.Load() == lostBefore {
		time.Sleep(100 * time.Millisecond)
	}
	if lostNow := c.lostCount.Load(); lostNow > lostBefore && failCount == 0 {
		recordErr(fmt.Errorf("connection lost during publishing (the broker may have rejected the messages, e.g. ACL denied)"))
	}

	c.producedCount += successCount

	errMu.Lock()
	defer errMu.Unlock()
	if failCount > 0 {
		return fmt.Errorf("failed to publish %d of %d message(s) to topic '%s': %w",
			failCount, config.Repeat, config.Topic, firstErr)
	}

	log.Printf("Total messages published: %d", config.Repeat)
	return nil
}

// SubscribeMessage 订阅消息
func (c *Client) SubscribeMessage(config *SubscribeConfig) error {

	if c.client == nil || !c.client.IsConnected() {
		return fmt.Errorf("MQTT client is not connected")
	}

	// 设置默认值
	if config.QoS < 0 || config.QoS > 2 {
		config.QoS = 0
	}

	// 创建消息处理函数
	messageHandler := func(client mqtt.Client, msg mqtt.Message) {
		// AI Modified: 记录消费的消息总数
		c.consumedCount++

		mqttMsg := &Message{
			Topic:      msg.Topic(),
			QoS:        int(msg.Qos()),
			Retained:   msg.Retained(),
			Payload:    string(msg.Payload()),
			MessageID:  msg.MessageID(),
			ReceivedAt: time.Now(),
		}

		var success bool
		if config.Handler != nil {
			success = config.Handler(mqttMsg)
		} else {
			// 默认处理逻辑
			success = true
			if config.PrintLog {
				log.Printf("Received message: Topic=%s, QoS=%d, Retained=%v, Payload=%s",
					mqttMsg.Topic, mqttMsg.QoS, mqttMsg.Retained, mqttMsg.Payload)
			}
		}

		// 如果处理成功，自动确认消息
		if success {
			msg.Ack()
		}
	}

	// 订阅主题
	token := c.client.Subscribe(config.Topic, byte(config.QoS), messageHandler)
	token.Wait()

	if token.Error() != nil {
		return fmt.Errorf("failed to subscribe to topic '%s': %w", config.Topic, token.Error())
	}

	// 检查 SUBACK 返回码：0x80 表示订阅被服务端拒绝（通常是无权限或非法主题过滤器），
	// token.Error() 只反映传输层错误，不会携带该信息，必须显式检查
	if subToken, ok := token.(*mqtt.SubscribeToken); ok {
		for topic, code := range subToken.Result() {
			if code == 0x80 {
				return fmt.Errorf("subscribe to topic '%s' was refused by the broker (return code 0x80, usually means not authorized or invalid topic filter)", topic)
			}
			if code > 2 {
				return fmt.Errorf("subscribe to topic '%s' failed with broker return code 0x%02x", topic, code)
			}
		}
	}

	log.Printf("Subscribed to topic '%s' with QoS %d", config.Topic, config.QoS)

	// 设置超时
	if config.Timeout > 0 {
		timer := time.NewTimer(time.Duration(config.Timeout) * time.Second)
		select {
		case <-timer.C:
			log.Printf("Subscription timeout after %d seconds", config.Timeout)
		case <-c.ctx.Done():
			log.Printf("Subscription canceled")
		}
	} else {
		// 如果没有设置超时，一直运行直到被中断
		log.Printf("Subscribed and waiting for messages. Press Ctrl+C to stop...")

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		select {
		case <-sigChan:
			log.Printf("Subscription interrupted by signal")
		case <-c.ctx.Done():
			log.Printf("Subscription canceled")
		}
	}

	// 取消订阅
	token = c.client.Unsubscribe(config.Topic)
	token.Wait()

	log.Printf("Unsubscribed from topic '%s'", config.Topic)

	return nil
}
