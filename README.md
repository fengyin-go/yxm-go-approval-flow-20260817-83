# 审批流系统（approval-flow）

一个纯 Go 标准库（`net/http`，零第三方依赖）实现的审批流后端服务。采用 `cmd/internal/pkg` 标准工程分层，可编译、可测试、可运行。

## 功能特性

- 部门与申请人管理：申请人归属部门，跨实体校验（删除部门/申请人前检查引用）。
- 审批模板与节点：模板由有序节点链构成，节点支持审批角色、顺序唯一性校验。
- 审批单状态机：`draft → pending → approved / rejected / canceled`，另支持 `pending → draft` 撤回。
- 审批流转：提交、逐节点通过、驳回、转交、催办、撤销、撤回。
- 批量操作：批量提交 / 批量通过 / 批量驳回。
- 审批通知：提交/通过/驳回/催办自动生成通知，支持已读、全部已读、未读数。
- 多维度统计：状态分布、模板分布、申请人分布、部门统计、审批效率（平均时长/逾期）、节点工作量、按月趋势。

## 目录结构

```
origin/
├── cmd/server/main.go
├── internal/
│   ├── app/          # 依赖装配
│   ├── config/       # 环境变量配置
│   ├── model/        # 领域模型 + 校验 + 状态机
│   ├── store/        # 数据访问接口 + 内存实现
│   ├── service/      # 业务逻辑（审批流转/统计/通知）
│   └── handler/      # HTTP 路由 + 处理器
└── pkg/
    ├── httpx/        # 统一响应/分页/JSON
    ├── idgen/        # ID 与短码生成
    └── logger/       # 分级日志
```

## 运行

```bash
cd origin
go run ./cmd/server
# 或
go build -o approval-server ./cmd/server && ./approval-server
```

环境变量：

| 变量 | 默认 | 说明 |
|------|------|------|
| `PORT` | 8080 | 监听端口 |
| `ADDR` | `:8080` | 监听地址（优先于 PORT） |
| `MAX_PAGE_SIZE` | 100 | 分页最大每页条数 |
| `LOG_LEVEL` | info | debug / info / warn / error |

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误码 400/404/409/500。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST/GET/PUT/DELETE | `/api/departments` | 部门 CRUD |
| POST/GET/PUT/DELETE | `/api/applicants` | 申请人 CRUD |
| POST/GET/PUT/DELETE | `/api/templates` | 模板 CRUD |
| GET | `/api/templates/{id}/nodes` | 模板节点列表 |
| POST | `/api/templates/{id}/nodes` | 追加节点 |
| PUT/DELETE | `/api/nodes/{id}` | 更新/删除节点 |
| POST/GET/PUT/DELETE | `/api/requests` | 审批单 CRUD |
| POST | `/api/requests/{id}/submit` | 提交 |
| POST | `/api/requests/{id}/approve` | 当前节点通过 |
| POST | `/api/requests/{id}/reject` | 驳回 |
| POST | `/api/requests/{id}/cancel` | 撤销草稿 |
| POST | `/api/requests/{id}/withdraw` | 撤回（回到草稿） |
| POST | `/api/requests/{id}/transfer` | 转交 |
| POST | `/api/requests/{id}/remind` | 催办 |
| POST | `/api/requests/batch-submit` | 批量提交 |
| POST | `/api/requests/batch-approve` | 批量通过 |
| POST | `/api/requests/batch-reject` | 批量驳回 |
| GET | `/api/records` | 审批记录列表 |
| GET | `/api/notifications` | 通知列表 |
| PUT | `/api/notifications/{id}/read` | 标记已读 |
| PUT | `/api/notifications/read-all` | 全部已读 |
| GET | `/api/notifications/unread-count` | 未读数 |
| GET | `/api/stats/requests` | 审批单统计 |
| GET | `/api/stats/departments` | 部门统计 |
| GET | `/api/stats/efficiency` | 审批效率 |
| GET | `/api/stats/nodes` | 节点工作量 |
| GET | `/api/stats/monthly` | 按月趋势 |

## 业务闭环示例

```bash
# 1. 建部门 + 申请人
curl -s -X POST localhost:8080/api/departments -d '{"name":"研发部"}'
curl -s -X POST localhost:8080/api/applicants -d '{"name":"张三","email":"z@x.com","department_id":"<dept_id>"}'

# 2. 建模板 + 两个节点
curl -s -X POST localhost:8080/api/templates -d '{"name":"报销审批"}'
curl -s -X POST localhost:8080/api/templates/<tmpl_id>/nodes -d '{"name":"直属主管","order":1}'
curl -s -X POST localhost:8080/api/templates/<tmpl_id>/nodes -d '{"name":"财务","order":2}'

# 3. 创建审批单并提交
curl -s -X POST localhost:8080/api/requests -d '{"title":"差旅报销","template_id":"<tmpl_id>","applicant_id":"<app_id>"}'
curl -s -X POST localhost:8080/api/requests/<req_id>/submit

# 4. 逐节点通过
curl -s -X POST localhost:8080/api/requests/<req_id>/approve -d '{"approver_id":"boss"}'
curl -s -X POST localhost:8080/api/requests/<req_id>/approve -d '{"approver_id":"finance"}'
```

## 测试

```bash
go test ./...
```
