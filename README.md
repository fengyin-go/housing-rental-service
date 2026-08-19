# 房屋租赁服务（rental）

纯 Go 标准库实现的房屋租赁管理后端，零第三方依赖。**金额字段统一使用「分」为单位（int64）。**

## 运行

```bash
go run ./cmd/server
# 默认监听 :8080，可通过 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量配置
```

## API

### 房源

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/properties | 创建房源 |
| GET | /api/properties?status=&keyword=&max_rent=&page=&size= | 分页查询房源 |
| GET | /api/properties/{id} | 查询房源 |
| PUT | /api/properties/{id} | 更新房源 |
| PATCH | /api/properties/{id}/status | 变更房源状态（vacant/rented/offline） |
| DELETE | /api/properties/{id} | 删除房源 |

### 租客

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/tenants | 创建租客 |
| GET | /api/tenants?keyword=&page=&size= | 分页查询租客 |
| GET | /api/tenants/{id} | 查询租客 |
| PUT | /api/tenants/{id} | 更新租客 |
| DELETE | /api/tenants/{id} | 删除租客 |

### 合同

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/contracts | 创建合同（草稿） |
| GET | /api/contracts?status=&property_id=&tenant_id=&page=&size= | 分页查询合同 |
| GET | /api/contracts/{id} | 查询合同 |
| POST | /api/contracts/{id}/activate | 激活合同（占用房源） |
| POST | /api/contracts/{id}/terminate | 终止合同（释放房源） |
| POST | /api/contracts/{id}/expire | 标记到期（释放房源） |
| DELETE | /api/contracts/{id} | 删除合同 |

### 账单

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/bills | 生成账期账单（body: `{"contract_id","period"}`） |
| GET | /api/bills?status=&tenant_id=&period=&page=&size= | 分页查询账单 |
| GET | /api/bills/{id} | 查询账单 |
| POST | /api/bills/{id}/pay | 缴费（body: `{"method":"cash"/"transfer"}`，生成缴费记录） |
| POST | /api/bills/{id}/overdue | 标记逾期 |
| DELETE | /api/bills/{id} | 删除账单 |

### 缴费记录

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/payments?method=&tenant_id=&page=&size= | 分页查询缴费记录 |
| GET | /api/payments/{id} | 查询缴费记录 |
| GET | /api/stats/payments | 缴费方式统计 |

### 报修

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/repairs | 创建报修单 |
| GET | /api/repairs?status=&property_id=&tenant_id=&page=&size= | 分页查询报修单 |
| GET | /api/repairs/{id} | 查询报修单 |
| PATCH | /api/repairs/{id}/status | 状态流转（pending→processing→resolved / pending→rejected） |
| DELETE | /api/repairs/{id} | 删除报修单 |

### 统计

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/revenue?period=YYYY-MM | 已缴收入统计 |
| GET | /api/stats/properties | 房源与入住率统计 |
| GET | /api/stats/pending-bills?tenant_id= | 待缴/逾期账单 |
| GET | /api/stats/expiring-contracts?days=30 | 近期到期合同提醒 |
| GET | /api/tenants/{id}/bill-summary | 租客账单汇总 |

### 批量与导出

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/tenants/batch | 批量创建租客（部分成功不阻断） |
| POST | /api/bills/batch-overdue | 合同下未缴账单批量标记逾期 |
| GET | /api/export | 全量数据导出 |

## 业务说明

- **合同状态机**：`draft → active → expired/terminated`，激活时占用房源（房源需为空置），终止/到期时释放房源。
- **账单状态机**：`unpaid → paid/overdue`，`overdue → paid`，仅生效中的合同可生成账单，同一合同同一账期仅一张。
- **金额单位**：所有金额（月租金、押金、账单金额）均为整数「分」。

## 分层

- `cmd/server` 入口；`internal/app` 依赖装配；`internal/config` 环境变量配置。
- `internal/model` 领域模型与状态机；`internal/store` 内存存储；`internal/service` 业务逻辑；`internal/handler` HTTP 路由。
- `pkg/httpx`、`pkg/idgen`、`pkg/logger` 通用工具。
