// main.go - 仪表盘服务，用于收集边缘节点执行结果并生成HTML报告
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"os"
	"time"
)

// Result 执行结果结构体
type Result struct {
	UserID       string `json:"user_id"` // 用户ID
	RegisterDays int    `json:"register_days"`
	OrderCount   int    `json:"order_count"`
	Status       string `json:"status"` // 执行状态
}

// main 主函数，程序入口点
func main() {
	// 运行一个小批量测试，针对边缘节点收集结果
	edge := os.Getenv("EDGE_ADDR")
	if edge == "" {
		edge = "http://edge:8081"
	}

	// 总测试次数
	total := 30
	results := []Result{}

	// 创建HTTP客户端，设置超时时间
	client := &http.Client{Timeout: 5 * time.Second}

	// 循环发送测试请求
	for i := 1; i <= total; i++ {
		uid := fmt.Sprintf("user_%d", i)
		registerDays := 5 + i
		orderCount := int(1 + math.Pow(-1, float64(i)))

		// 构造测试数据
		payload := map[string]interface{}{
			"user_id": uid,
			"user":    map[string]interface{}{"id": uid, "register_days": registerDays, "order_count": orderCount},
			"region":  "CN",
			"ml":      map[string]float64{"score": 0.1},
		}
		b, _ := json.Marshal(payload)

		// 发送POST请求到边缘节点进行规则评估
		resp, err := client.Post(edge+"/eval/rule_notify", "application/json", bytes.NewReader(b))
		status := "ERROR"
		if err == nil {
			// 读取响应体
			body, _ := ioutil.ReadAll(resp.Body)
			resp.Body.Close()

			// 解析响应JSON
			var er map[string]interface{}
			_ = json.Unmarshal(body, &er)

			// 根据响应结果确定状态
			if m, ok := er["matched"].(bool); ok && m {
				if e, ok2 := er["error"].(string); ok2 && e != "" {
					status = "LIMITED"
				} else {
					status = "MATCHED"
				}
			} else {
				// 更详细地处理未匹配的情况
				if e, ok := er["error"].(string); ok && e == "rule not found" {
					status = "NO_RULE"
				} else {
					status = "SKIPPED"
				}
			}
		}

		// 添加结果到结果集
		results = append(results, Result{UserID: uid, RegisterDays: registerDays, OrderCount: orderCount, Status: status})
		time.Sleep(100 * time.Millisecond)
	}

	// 生成HTML报告
	tpl := `<!doctype html>
<html><head><meta charset="utf-8"><title>灰度发布仪表盘</title></head><body>
<h1>灰度发布仪表盘</h1>
<p><strong>说明:</strong></p>
<ul>
<li><strong>MATCHED</strong>: 规则匹配成功</li>
<li><strong>SKIPPED</strong>: 规则存在但未匹配</li>
<li><strong>LIMITED</strong>: 规则匹配但被限流</li>
<li><strong>NO_RULE</strong>: 未找到规则</li>
<li><strong>ERROR</strong>: 请求错误</li>
</ul>
<table border="1" cellpadding="6">
<tr><th>用户</th><th>注册时长</th><th>下单次数</th><th>状态</th></tr>
{{range .}}
<tr><td>{{.UserID}}</td><td>{{.RegisterDays}}</td><td>{{.OrderCount}}</td><td>{{.Status}}</td></tr>
{{end}}
</table>
</body></html>`

	// 解析并执行模板
	t := template.Must(template.New("dash").Parse(tpl))
	var buf bytes.Buffer
	t.Execute(&buf, results)

	// 写入文件
	os.MkdirAll("output", 0755)
	ioutil.WriteFile("output/gray_dashboard.html", buf.Bytes(), 0644)
	log.Println("dashboard generated: output/gray_dashboard.html")
}
