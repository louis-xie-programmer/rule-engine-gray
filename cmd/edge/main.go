// main.go - 规则引擎灰度发布边缘节点服务
package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/checker/decls"
	"github.com/segmentio/kafka-go"
	"rule-engine-gray/internal/model"
)

// 定义Kafka主题名称
const topic = "rule-upd"

// 全局变量定义
var kafkaAddr = "kafka:29092" // Kafka地址
var redisAddr = "redis:6379"  // Redis地址

// CompiledRule 编译后的规则结构体
type CompiledRule struct {
	Raw     model.Rule  // 原始规则
	Program cel.Program // 编译后的CEL程序
}

// 全局变量
var (
	currentMu sync.RWMutex                 // 当前规则读写锁
	current   = map[string]*CompiledRule{} // 当前生效规则映射表
	rdb       *redis.Client                // Redis客户端实例
	ctx       = context.Background()       // 上下文
)

// main 主函数，程序入口点
func main() {
	// 从环境变量获取Kafka地址，如果未设置则使用默认值
	if v := os.Getenv("KAFKA_ADDR"); v != "" {
		kafkaAddr = v
	}
	// 从环境变量获取Redis地址，如果未设置则使用默认值
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		redisAddr = v
	}

	// 初始化Redis客户端
	rdb = redis.NewClient(&redis.Options{Addr: redisAddr})
	// 测试Redis连接
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Println("redis ping failed:", err)
	} else {
		log.Println("connected to redis", redisAddr)
	}

	// 启动Kafka消费者协程
	go consumeKafka()

	// 注册HTTP处理函数
	http.HandleFunc("/eval/", evalHandler)
	addr := ":8081"
	log.Println("edge listening", addr, "kafka->", kafkaAddr)
	// 启动HTTP服务器
	log.Fatal(http.ListenAndServe(addr, nil))
}

// consumeKafka 消费Kafka消息，接收规则更新
func consumeKafka() {
	// 创建Kafka读取器
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaAddr},
		Topic:   topic,
		GroupID: "edge-group-1",
	})
	defer r.Close()
	log.Println("kafka consumer started")

	// 循环读取消息
	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Println("kafka read err:", err)
			time.Sleep(time.Second)
			continue
		}

		// 解析规则JSON
		var ru model.Rule
		if err := json.Unmarshal(m.Value, &ru); err != nil {
			log.Println("invalid rule json", err)
			continue
		}
		log.Printf("got rule %s ver=%s\n", ru.ID, ru.Version)

		// 构建规则（编译CEL表达式）
		cr, err := buildRule(ru)
		if err != nil {
			log.Println("compile error", err)
			continue
		}

		// 更新当前规则
		currentMu.Lock()
		current[ru.ID] = cr
		currentMu.Unlock()
	}
}

// buildRule 构建规则，编译CEL表达式
func buildRule(r model.Rule) (*CompiledRule, error) {
	// 创建CEL环境，声明变量类型
	env, err := cel.NewEnv(
		cel.Declarations(
			// 声明user变量为字符串到动态类型的映射
			decls.NewVar("user", decls.NewMapType(decls.String, decls.Dyn)),
			// 声明ml变量为字符串到动态类型的映射
			decls.NewVar("ml", decls.NewMapType(decls.String, decls.Dyn)),
			// 声明region变量为字符串类型
			decls.NewVar("region", decls.String),
		),
	)
	if err != nil {
		return nil, err
	}

	// 解析CEL表达式
	ast, iss := env.Parse(r.Condition)
	if iss != nil && iss.Err() != nil {
		return nil, iss.Err()
	}

	// 检查CEL表达式
	checked, iss := env.Check(ast)
	if iss != nil && iss.Err() != nil {
		return nil, iss.Err()
	}

	// 生成CEL程序
	prg, err := env.Program(checked)
	if err != nil {
		return nil, err
	}

	// 返回编译后的规则
	return &CompiledRule{Raw: r, Program: prg}, nil
}

// EvalResult 评估结果结构体
type EvalResult struct {
	Matched bool   `json:"matched"`                // 是否匹配
	Error   string `json:"error,omitempty"`        // 错误信息
	UsedVer string `json:"used_version,omitempty"` // 使用的规则版本
}

// evalHandler HTTP处理器，处理规则评估请求
func evalHandler(w http.ResponseWriter, r *http.Request) {
	// 从URL路径中提取规则ID
	id := strings.TrimPrefix(r.URL.Path, "/eval/")
	if id == "" {
		http.Error(w, "missing id", 400)
		return
	}

	// 读取请求体
	body, _ := io.ReadAll(r.Body)
	var facts map[string]interface{}
	_ = json.Unmarshal(body, &facts)

	// 执行规则评估
	res := evalWithGray(id, facts)
	b, _ := json.Marshal(res)

	// 返回JSON响应
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

// evalWithGray 带灰度检查的规则评估
func evalWithGray(ruleID string, facts map[string]interface{}) EvalResult {
	// 查找规则
	currentMu.RLock()
	cr, ok := current[ruleID]
	currentMu.RUnlock()
	if !ok {
		return EvalResult{Matched: false, Error: "rule not found"}
	}

	// 灰度检查：根据user_id进行简单百分比判断
	strat := cr.Raw.Strategy
	if strat.Type == "percentage" && strat.Percentage > 0 {
		uid := fmt.Sprint(facts["user_id"])
		if !userInPercentage(uid, strat.Percentage) {
			return EvalResult{Matched: false, Error: "skipped by gray", UsedVer: cr.Raw.Version}
		}
	}

	// 准备CEL执行环境变量
	envMap := map[string]interface{}{}
	if u, ok := facts["user"]; ok {
		envMap["user"] = u
	}
	if ml, ok := facts["ml"]; ok {
		envMap["ml"] = ml
	}
	if rg, ok := facts["region"]; ok {
		envMap["region"] = rg
	}

	// 执行CEL表达式评估
	out, _, err := cr.Program.Eval(envMap)
	if err != nil {
		return EvalResult{Matched: false, Error: fmt.Sprintf("eval error: %v", err), UsedVer: cr.Raw.Version}
	}

	// 检查评估结果是否为布尔类型且为true
	val := out.Value()
	b, ok := val.(bool)
	if !ok || !b {
		return EvalResult{Matched: false, UsedVer: cr.Raw.Version}
	}

	// 限流检查：使用Redis令牌桶算法进行简单限流
	key := fmt.Sprintf("tb:%s", cr.Raw.ID)
	allowed, err := allowToken(key, cr.Raw.LimitPerSecond)
	if err != nil {
		log.Println("token error", err)
	}
	if !allowed {
		return EvalResult{Matched: false, Error: "rate limit", UsedVer: cr.Raw.Version}
	}

	// 执行动作：调用Webhook
	if cr.Raw.Action.Type == "call_webhook" {
		go callWebhook(cr.Raw.Action.Params, facts)
	}

	return EvalResult{Matched: true, UsedVer: cr.Raw.Version}
}

// userInPercentage 判断用户是否在指定的百分比范围内
func userInPercentage(uid string, pct int) bool {
	if uid == "" {
		return false
	}
	// 使用SHA1哈希用户ID并转换为数值，然后对100取模判断是否在百分比范围内
	h := sha1.Sum([]byte(uid))
	hexs := hex.EncodeToString(h[:])
	v, _ := strconv.ParseUint(hexs[:8], 16, 64)
	return int(v%100) < pct
}

// allowToken 使用Redis实现简单的令牌桶限流算法
func allowToken(key string, limit int) (bool, error) {
	// 如果限制小于等于0，则不限流
	if limit <= 0 {
		return true, nil
	}

	// 使用Redis的INCR命令实现简单的漏桶算法，在一秒窗口期内递增计数器
	cnt, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}

	// 如果是第一次访问，则设置过期时间
	if cnt == 1 {
		rdb.Expire(ctx, key, time.Second)
	}

	// 检查是否超过限制
	if int(cnt) > limit {
		return false, nil
	}
	return true, nil
}

// callWebhook 异步调用Webhook
func callWebhook(params map[string]interface{}, facts map[string]interface{}) {
	// 获取Webhook URL
	urlI, ok := params["url"]
	if !ok {
		return
	}
	url := fmt.Sprint(urlI)

	// 构造请求载荷
	payload := map[string]interface{}{
		"facts":  facts,
		"action": params,
		"ts":     time.Now().UTC(),
	}
	b, _ := json.Marshal(payload)

	// 创建HTTP客户端，设置超时时间
	client := &http.Client{Timeout: 3 * time.Second}

	// 最多重试3次
	for i := 0; i < 3; i++ {
		resp, err := client.Post(url, "application/json", bytes.NewReader(b))
		if err != nil {
			log.Println("webhook error", err)
			// 指数退避重试
			time.Sleep(time.Duration(200*(1<<i)) * time.Millisecond)
			continue
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
		return
	}
}
