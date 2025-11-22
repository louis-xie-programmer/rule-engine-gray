// main.go - 规则发布服务
package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
	"rule-engine-gray/internal/model"
)

// 定义Kafka主题名称
const topic = "rule-upd"

// Kafka地址，默认值
var kafkaAddr = "kafka:29092"

// main 主函数，程序入口点
func main() {
	// 从环境变量获取Kafka地址，如果未设置则使用默认值
	if v := os.Getenv("KAFKA_ADDR"); v != "" {
		kafkaAddr = v
	}
	
	// 创建Kafka写入器
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{kafkaAddr},
		Topic:   topic,
	})
	defer w.Close()

	// 创建HTTP路由
	mux := http.NewServeMux()
	
	// 注册发布规则的处理函数
	mux.HandleFunc("/publish", func(wr http.ResponseWriter, r *http.Request) {
		// 读取请求体
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(wr, err.Error(), 400)
			return
		}
		
		// 验证规则JSON格式
		var ru model.Rule
		if err := json.Unmarshal(body, &ru); err != nil {
			http.Error(wr, "invalid rule json:"+err.Error(), 400)
			return
		}
		
		// 如果没有提供版本号，则以当前时间作为版本号
		if ru.Version == "" {
			ru.Version = time.Now().UTC().Format(time.RFC3339)
			b, _ := json.Marshal(ru)
			body = b
		}
		
		// 将规则写入Kafka
		err = w.WriteMessages(context.Background(), kafka.Message{
			Key:   []byte(ru.ID),  // 使用规则ID作为消息键
			Value: body,           // 消息体为规则JSON
		})
		if err != nil {
			log.Println("kafka write error:", err)
			http.Error(wr, err.Error(), 500)
			return
		}
		
		// 返回成功响应
		wr.Write([]byte(`{"status":"ok"}`))
	})

	// 启动HTTP服务器
	addr := ":8080"
	log.Println("publisher listening", addr, "kafka->", kafkaAddr)
	log.Fatal(http.ListenAndServe(addr, mux))
}