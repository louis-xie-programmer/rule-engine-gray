#!/bin/bash
# 发送优惠券规则到发布者
curl -s -X POST http://localhost:8080/publish -H 'Content-Type: application/json' -d '{
  "id":"coupon_rule",
  "version":"v1",
  "enabled":true,
  "condition":"user[\"register_days\"] < 30 && user[\"order_count\"] == 0 && ml[\"score\"] < 0.3",
  "action":{"type":"call_webhook","params":{"url":"http://webhook-server:9090/coupon"}},
  "strategy":{"type":"percentage","percentage":10},
  "limit_per_second": 100
}' | jq