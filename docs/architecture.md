# 系统架构

组件说明：
- Publisher（发布者）: 提供HTTP API用于将规则JSON发布到Kafka主题`rule-upd`。
- Kafka: 消息总线，负责将规则更新传递给边缘节点。
- Edge（边缘节点）: 消费规则，编译CEL表达式，评估请求，进行限流并调用Webhook。
- Redis: 用于令牌桶算法和可选的缓存功能。
- Webhook: 动作执行的接收器（模拟服务）。
- Dashboard（仪表盘）: 收集运行时结果并生成HTML报告。