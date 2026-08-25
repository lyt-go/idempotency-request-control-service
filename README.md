# 幂等 / 去重服务

纯 Go 标准库（`net/http`）实现的后端服务，零第三方依赖，标准分层（cmd/internal/pkg），开箱即跑。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT/ADDR/MAX_PAGE_SIZE 环境变量覆盖
```

## 业务实体

Key（幂等键）、Request（请求记录）、DedupRule（去重规则）、CacheEntry（缓存条目）、Policy（幂等策略）、CleanupJob（过期清理任务）

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`。

| 模块 | 接口 | 说明 |
|------|------|------|
| keys | POST /api/keys | 创建Key |
| keys | GET /api/keys | 列表查询（分页+筛选） |
| keys | GET /api/keys/{id} | 详情 |
| keys | PUT /api/keys/{id} | 更新 |
| keys | DELETE /api/keys/{id} | 删除 |
| keys | PATCH /api/keys/{id}/status | 状态流转 |
| requests | POST /api/requests | 创建Request |
| requests | GET /api/requests | 列表查询（分页+筛选） |
| requests | GET /api/requests/{id} | 详情 |
| requests | DELETE /api/requests/{id} | 删除 |
| dedup-rules | POST /api/dedup-rules | 创建DedupRule |
| dedup-rules | GET /api/dedup-rules | 列表查询（分页+筛选） |
| dedup-rules | GET /api/dedup-rules/{id} | 详情 |
| dedup-rules | PUT /api/dedup-rules/{id} | 更新 |
| dedup-rules | DELETE /api/dedup-rules/{id} | 删除 |
| dedup-rules | PATCH /api/dedup-rules/{id}/status | 状态流转 |
| cache-entries | POST /api/cache-entries | 创建CacheEntry |
| cache-entries | GET /api/cache-entries | 列表查询（分页+筛选） |
| cache-entries | GET /api/cache-entries/{id} | 详情 |
| cache-entries | PUT /api/cache-entries/{id} | 更新 |
| cache-entries | DELETE /api/cache-entries/{id} | 删除 |
| cache-entries | PATCH /api/cache-entries/{id}/status | 状态流转 |
| policies | POST /api/policies | 创建Policy |
| policies | GET /api/policies | 列表查询（分页+筛选） |
| policies | GET /api/policies/{id} | 详情 |
| policies | PUT /api/policies/{id} | 更新 |
| policies | DELETE /api/policies/{id} | 删除 |
| policies | PATCH /api/policies/{id}/status | 状态流转 |
| cleanup-jobs | POST /api/cleanup-jobs | 创建CleanupJob |
| cleanup-jobs | GET /api/cleanup-jobs | 列表查询（分页+筛选） |
| cleanup-jobs | GET /api/cleanup-jobs/{id} | 详情 |
| cleanup-jobs | PUT /api/cleanup-jobs/{id} | 更新 |
| cleanup-jobs | DELETE /api/cleanup-jobs/{id} | 删除 |
| cleanup-jobs | PATCH /api/cleanup-jobs/{id}/status | 状态流转 |
| stats | GET /api/stats/overview | 全局统计总览 |

## 说明

- 数据存储为内存实现，重启即清空。
- 金额/时间等数值字段统一采用整数（分 / 秒 / 毫秒 / Unix 时间戳），避免浮点精度问题。
