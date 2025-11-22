// main.go - Webhook回调服务端
package main

import (
    "encoding/json"
    "io"
    "log"
    "net/http"
    "time"
)

// Resp Webhook响应结构体
type Resp struct {
    Status string      `json:"status"`  // 状态
    Time   time.Time   `json:"time"`    // 时间戳
    Body   interface{} `json:"body"`    // 请求体内容
}

// callback Webhook回调处理函数
func callback(w http.ResponseWriter, r *http.Request) {
    // 读取请求体
    b, _ := io.ReadAll(r.Body)
    log.Printf("[webhook] received: %s\n", string(b))
    
    // 解析请求体
    var obj interface{}
    _ = json.Unmarshal(b, &obj)
    
    // 构造响应
    res := Resp{Status: "ok", Time: time.Now().UTC(), Body: obj}
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(res)
}

// main 主函数，程序入口点
func main() {
    // 注册Webhook回调处理函数
    http.HandleFunc("/callback", callback)
    log.Println("webhook server listening :9090")
    // 启动HTTP服务器
    log.Fatal(http.ListenAndServe(":9090", nil))
}