# F2 自定义存储网关 API 服务

基于 Go 语言构建的分层存储网关，支持本地磁盘（热数据区）和 MinIO（冷数据区）的自动分层管理。同时集成危化品双人复核管控模块。

## 功能特性

### 1. 网关模块
- 标准 RESTful API 接口（上传/下载/查询/删除）
- 对象上传时自动存储到本地热数据区
- 下载时根据 `storage_class` 自动选择数据源
- COLD 文件自动从 MinIO 流式拉取并返回，对用户完全透明

### 2. 策略监控模块
- 异步定时扫描本地磁盘
- 监控磁盘使用率
- 跟踪文件最后访问时间（atime）和访问频次
- 定期输出存储状态报告

### 3. 分层迁移模块
- **自动迁移触发条件**：
  - 本地磁盘占用率超过 80%（可配置）
  - 文件超过 30 天未访问（可配置）
- 流式迁移至 MinIO 冷存储
- PostgreSQL 元数据库自动更新 `storage_class` 从 HOT 到 COLD
- 迁移完成后自动删除本地副本
- 支持紧急迁移模式（磁盘超阈值时优先迁移最久未访问的文件）

### 4. 危化品双人复核模块
- **甲类剧毒品管控**：A 类危化品操作必须经过双人复核
- **NFC 工牌验证**：H5 端支持 Web NFC API 扫描技术员工牌
- **复核流程**：依次扫描两位不同技术员的工牌，后端验证权限
- **状态流转**：复核通过后自动更新危化品状态
- **H5 前端**：响应式移动端界面，支持 NFC 扫描和手动输入

## 技术栈

| 组件 | 技术选型 |
|------|----------|
| 语言 | Go 1.21+ |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | PostgreSQL |
| 对象存储 | MinIO |
| 定时任务 | cron |
| 配置管理 | Viper |
| 日志 | Logrus |

## 项目结构

```
F2/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── api/
│   │   └── handler.go           # REST API 处理器
│   ├── config/
│   │   └── config.go            # 配置管理
│   ├── migrator/
│   │   └── migrator.go          # 分层迁移模块
│   ├── model/
│   │   └── file.go              # 数据模型
│   ├── monitor/
│   │   └── monitor.go           # 策略监控模块
│   ├── repository/
│   │   ├── db.go                # 数据库连接
│   │   ├── file_repo.go         # 文件元数据仓储
│   │   └── migration.go         # 数据库迁移
│   ├── service/
│   │   └── storage_service.go   # 存储服务层
│   └── storage/
│       ├── local.go             # 本地磁盘存储
│       └── minio.go             # MinIO 客户端封装
├── pkg/
│   └── logger/
│       └── logger.go            # 日志工具
├── configs/
│   └── config.yaml              # 配置文件
├── docker-compose.yml           # 依赖服务编排
├── Makefile                     # 构建脚本
└── go.mod
```

## 快速开始

### 1. 启动依赖服务

```bash
docker-compose up -d
```

这会启动：
- PostgreSQL (端口 5432)
- MinIO (端口 9000, 控制台 9001)

### 2. 配置

复制并修改配置文件：

```bash
cp configs/config.yaml config.yaml
# 或使用环境变量
cp .env.example .env
```

### 3. 安装依赖并运行

```bash
# 下载依赖
make deps

# 运行服务
make run
```

服务将在 `http://localhost:8080` 启动。

## API 接口

### 上传文件
```http
POST /api/v1/objects
Content-Type: multipart/form-data

file: <文件内容>
```

响应：
```json
{
  "file_id": "uuid-string",
  "name": "filename.txt",
  "size": 1024
}
```

### 下载文件
```http
GET /api/v1/objects/:id
```

响应头：
- `X-Storage-Class`: HOT / COLD
- 标准 HTTP 文件下载响应

### 查询文件元数据
```http
GET /api/v1/objects/:id/meta
```

### 列出文件
```http
GET /api/v1/objects?offset=0&limit=20
```

### 删除文件
```http
DELETE /api/v1/objects/:id
```

### 健康检查
```http
GET /health
```

## 危化品双人复核 API

### 危化品管理

#### 创建危化品
```http
POST /api/v1/chemicals
Content-Type: application/json

{
  "name": "氰化钾",
  "cas": "151-50-8",
  "category": "A",
  "location": "A-01-01",
  "quantity": 500,
  "unit": "g",
  "hazard_level": "剧毒"
}
```

#### 列出危化品
```http
GET /api/v1/chemicals?offset=0&limit=20&category=A
```

#### 获取危化品详情
```http
GET /api/v1/chemicals/:id
```

### 用户管理

#### 创建用户
```http
POST /api/v1/users
Content-Type: application/json

{
  "name": "张三",
  "nfc_id": "NFC001",
  "role": "technician",
  "department": "实验室A",
  "phone": "13800138000"
}
```

#### NFC 验证
```http
POST /api/v1/nfc/scan
Content-Type: application/json

{
  "nfc_id": "NFC001"
}
```

### 双人复核流程

#### 1. 发起复核
```http
POST /api/v1/reviews
Content-Type: application/json

{
  "chemical_id": "chemical-uuid",
  "action": "DISPENSE",
  "target_status": "IN_USE",
  "remarks": "领用出库"
}
```

#### 2. 第一位技术员复核
```http
POST /api/v1/reviews/:id/first
Content-Type: application/json

{
  "nfc_id": "NFC001",
  "is_reject": false,
  "reason": ""
}
```

#### 3. 第二位技术员复核
```http
POST /api/v1/reviews/:id/second
Content-Type: application/json

{
  "nfc_id": "NFC002",
  "is_reject": false,
  "reason": ""
}
```

#### 获取复核记录
```http
GET /api/v1/reviews?chemical_id=xxx&offset=0&limit=20
```

## H5 前端访问

启动服务后，访问 `http://localhost:8080/h5` 即可使用移动端双人复核界面：

1. **危化品列表**：查看所有危化品及其状态
2. **复核记录**：查看历史复核记录
3. **双人复核**：
   - 选择甲类剧毒品
   - 点击"开始双人复核"
   - 扫描第一位技术员 NFC 工牌
   - 扫描第二位技术员 NFC 工牌（需与第一位不同）
   - 复核通过后自动更新危化品状态

*注意：NFC 功能需要在支持 Web NFC API 的浏览器（Chrome Android）中使用，其他设备可手动输入 NFC ID 进行调试。*

## 配置说明

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `migrator.disk_usage_threshold` | 磁盘使用率阈值（%），超过则触发迁移 | 80 |
| `migrator.cold_access_days` | 冷数据判定天数，超过未访问则迁移 | 30 |
| `migrator.cron` | 迁移任务 cron 表达式 | 每天凌晨2点 |
| `monitor.cron` | 监控任务 cron 表达式 | 每小时 |
| `storage.local_path` | 本地热数据存储路径 | ./data/hot |

## 数据流转

```
上传请求 → API 网关 → 本地磁盘 (HOT) → 元数据入库 (HOT)
                        ↓
                   定期监控
                        ↓
[ 磁盘 >80% 或 30天未访问 ] → 迁移服务
                        ↓
                流式上传到 MinIO
                        ↓
                更新元数据为 COLD
                        ↓
                删除本地副本

下载请求 → API 网关 ── 检查 storage_class ──┬─ HOT → 本地磁盘读取
                                            └─ COLD → MinIO 流式拉取
```

## 开发构建

```bash
# 构建二进制
make build

# 清理
make clean
```

## 注意事项

1. 首次启动会自动创建 PostgreSQL 表结构
2. MinIO Bucket 会自动创建（如不存在）
3. 本地存储目录会自动创建
4. atime 依赖于文件系统的挂载选项，请确保 not noatime

## 大文件迁移 Bug 修复说明

### 问题描述
在大文件（>2GB）并发从热区往冷区迁移时，存在以下严重问题：
1. 迁移任务由于 Context 超时中断
2. PostgreSQL 状态卡在不一致状态
3. 本地临时分片文件未清理
4. 磁盘空间被残留文件撑爆

### 修复方案

| 问题 | 修复措施 |
|------|----------|
| 状态不一致 | 新增 `MIGRATING` 中间状态，状态机流转：HOT → MIGRATING → COLD |
| 重复迁移 | 基于数据库乐观锁 + `TryMarkAsMigrating` 原子操作，防止并发重复迁移 |
| Context 超时 | 所有 MinIO 操作增加超时控制（单分片1小时，总迁移12小时） |
| 分片残留 | 使用 S3 Multipart Upload API，失败时调用 `AbortMultipartUpload` 清理 |
| 本地临时文件 | `CleanupTempFiles` 定期清理 `.tmp` / `.part` 文件 |
| 崩溃恢复 | 启动时扫描超过24小时的 MIGRATING 状态文件，自动回滚并清理 |
| 并发控制 | 信号量限制并发迁移数，默认同时迁移2个文件 |
| 节点标识 | 每个迁移实例生成唯一 `nodeID`，便于追踪问题 |

### 关键代码位置
- 状态模型：[file.go](file:///Users/kl/Documents/trae_projects/F2/internal/model/file.go)
- 状态迁移：[file_repo.go](file:///Users/kl/Documents/trae_projects/F2/internal/repository/file_repo.go)
- 分片上传：[minio.go](file:///Users/kl/Documents/trae_projects/F2/internal/storage/minio.go)
- 迁移核心：[migrator.go](file:///Users/kl/Documents/trae_projects/F2/internal/migrator/migrator.go)
- 临时文件清理：[local.go](file:///Users/kl/Documents/trae_projects/F2/internal/storage/local.go#L85-L124)
