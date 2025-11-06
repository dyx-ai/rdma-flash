# rdma-flash - 大模型下载与传输系统

rdma-flash 是一个用于大语言模型(LLM)的自动化下载、传输和同步系统。该系统支持从HuggingFace等平台自动下载热门模型，并通过RDMA技术进行高速传输。
底层传输环境构建依赖：https://github.com/dyx-ai/foundation.git

## 项目概述

本项目是一个完整的大模型管理平台，包含以下核心组件：

- **llm-prober**: 模型探针，定期抓取热门模型信息
- **llm-puller**: 模型下载器，并行下载大模型文件
- **llm-pusher**: 模型上传器，将模型推送到MinIO对象存储
- **llm-syncer**: 模型同步器，从MinIO同步模型到本地
- **llm-rtrans-agent**: RDMA传输代理，支持高速模型传输

## 系统架构

### 核心组件

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   llm-prober    │    │   llm-puller    │    │   llm-pusher    │
│                 │    │                 │    │                 │
│  • 抓取热门模型  │───▶│  • 并行下载模型  │───▶│  • 上传到MinIO  │
│  • 更新模型排名  │    │  • 重试机制     │    │  • 异步任务队列  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                        │                        │
         │                        │                        │
         ▼                        ▼                        ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   llm-syncer    │    │     MySQL       │    │     Redis       │
│                 │    │                 │    │                 │
│  • 模型同步     │    │  • 模型元数据    │    │  • 任务队列     │
│  • 状态管理     │    │  • 下载状态     │    │  • 缓存数据     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │
         │
         ▼
┌─────────────────┐
│llm-rtrans-agent │
│                 │
│  • RDMA传输     │
│  • 模型信息查询  │
│  • 传输状态回调  │
└─────────────────┘
```

### 数据传输流程

#### 1. 模型存在场景
1. 调用 `/api/v1/info/model` 接口查询模型信息
2. 成功返回模型大小和目录树
3. 目录树排序
4. 遍历调用trans-core接口传输目录
5. trans-agent回调状态写入缓存
6. 根据目录树重组目录
7. 模型详情写入缓存

#### 2. 模型不存在场景
1. 调用 `/api/v1/info/model` 接口查询模型信息
2. 失败：未查询到模型信息
3. 再次调用接口查询模型信息
4. 成功返回模型大小和目录树
5. 目录树排序
6. 遍历调用trans-core接口传输目录
7. trans-agent回调状态写入缓存
8. 根据目录树重组目录
9. 模型详情写入缓存

## 快速开始

### 环境要求

- Go 1.23+
- MySQL 5.7+
- Redis 6.0+
- MinIO 或兼容的S3存储
- Linux 系统（支持RDMA）

### 安装依赖

```bash
# 安装Go依赖
go mod tidy

# 安装系统依赖
sudo apt-get install aria2c mc
```

### 构建项目

```bash
# 构建所有组件
make prober
make puller
make pusher
make syncer
make agent

# 或构建单个组件
make prober    # 构建探针
make puller    # 构建下载器
make pusher    # 构建上传器
make syncer    # 构建同步器
make agent     # 构建传输代理
```

### 配置说明

#### llm-rtrans-agent 配置 (etc/fooagent.yaml)

```yaml
Name: fooagent
Host: 0.0.0.0
Port: 8888

IBDev: mlx5_2
IPInfo:
  Client: 10.208.63.11
  Server: 10.208.63.211
DataDir:
  Client: /data
  Server: /trans
Cache:
  Host: 10.208.63.11:6379
  Type: node
```

#### llm-syncer 配置 (llm.yaml)

```yaml
models:
  - name: "模型名称"
    rank: 1
```

### 运行服务

```bash
# 启动传输代理
./bin/llm-rtrans-agent -f etc/fooagent.yaml

# 启动探针（抓取热门模型）
./bin/llm-prober -p 100 -t 12

# 启动下载器
./bin/llm-puller -P 3 -t 300 -h 127.0.0.1 -p 6379

# 启动上传器
./bin/llm-pusher -P 3 -h 127.0.0.1 -p 6379

# 启动同步器
./bin/llm-syncer -f llm.yaml -d /trans -p 2
```

## API 接口

### 模型信息接口

#### 获取所有模型信息
- **URL**: `GET /api/v1/info/all`
- **描述**: 获取所有缓存的模型信息
- **响应**:
```json
{
  "requestId": "string",
  "msg": "string",
  "info": [
    {
      "name": "模型名称",
      "size": "模型大小",
      "tree": ["目录结构"]
    }
  ]
}
```

#### 根据名称获取模型信息
- **URL**: `GET /api/v1/info/model`
- **参数**: `name=模型名称`
- **描述**: 根据模型名称获取详细信息

#### 模型传输接口
- **URL**: `POST /api/v1/rtrans/model`
- **参数**: `name=模型名称`
- **描述**: 启动模型传输任务

#### 传输状态回调
- **URL**: `POST /api/v1/transcore/notify`
- **描述**: trans-core传输状态回调接口

## 核心特性

### 1. 智能模型发现
- 自动抓取HuggingFace等平台的趋势模型
- 基于权重排名的优先级下载
- 模型去重和状态管理

### 2. 高性能下载
- 多线程并行下载
- 支持断点续传
- 超时和重试机制
- 下载状态实时监控

### 3. 可靠传输
- 基于RDMA的高速传输
- 异步任务队列处理
- 传输状态追踪和回调
- 错误恢复机制

### 4. 存储管理
- MinIO对象存储集成
- 模型版本管理
- 存储空间监控
- 数据一致性保证

### 5. 状态管理
- MySQL持久化存储
- Redis缓存和队列
- 完整的生命周期管理
- 实时状态监控

## 开发指南

### 项目结构

```
rdma-flash/
├── aq/                    # 异步任务处理
├── docs/                  # 文档和图表
├── llm-prober/           # 模型探针
├── llm-puller/           # 模型下载器
├── llm-pusher/           # 模型上传器
├── llm-rtrans-agent/     # RDMA传输代理
│   ├── desc/             # API定义
│   ├── etc/              # 配置文件
│   ├── internal/         # 内部实现
│   └── docs/             # 代理文档
├── llm-syncer/           # 模型同步器
└── pkg/                  # 公共包
    ├── consts/           # 常量定义
    ├── orm/              # 数据库操作
    ├── types/            # 数据类型
    └── utils/            # 工具函数
```

### 添加新功能

1. **定义API接口** (在 `desc/` 目录下)
2. **实现业务逻辑** (在 `internal/logic/` 目录下)
3. **添加路由处理** (在 `internal/handler/` 目录下)
4. **更新配置文件** (在 `etc/` 目录下)

### 测试

```bash
# 运行单元测试
go test ./...

# 构建并测试单个组件
make prober && ./bin/llm-prober -p 10 -t 1
```

## 故障排除

### 常见问题

1. **下载失败**
   - 检查网络连接
   - 验证模型名称是否正确
   - 查看下载日志文件

2. **传输超时**
   - 检查RDMA网络配置
   - 验证服务器连接
   - 调整超时参数

3. **存储空间不足**
   - 清理临时文件
   - 扩展存储空间
   - 调整并行下载数量

### 日志查看

```bash
# 查看下载日志
tail -f /var/log/llm-pull/模型名称.log

# 查看上传日志
tail -f /var/log/llm-push/模型名称.log

# 查看系统日志
journalctl -u llm-服务名称
```

## 性能优化

### 配置建议

- **并行下载数**: 根据网络带宽调整（默认3）
- **超时时间**: 根据模型大小调整（默认300分钟）
- **缓存大小**: 根据可用内存调整Redis配置
- **存储路径**: 使用高速存储设备提升IO性能

### 监控指标

- 下载速度和时间
- 存储空间使用率
- 网络传输速率
- 系统资源占用

## 贡献指南

欢迎提交Issue和Pull Request来改进项目。

### 开发规范

1. 遵循Go代码规范
2. 添加必要的单元测试
3. 更新相关文档
4. 确保向后兼容性

## 许可证

本项目采用MIT许可证。详见LICENSE文件。

## 联系方式

如有问题或建议，请通过以下方式联系：

- 项目Issue: [GitHub Issues]
- 邮箱: [liu.lijing3@dyxnet.com]

---

**注意**: 本项目仍在积极开发中，API和配置可能会发生变化。建议在生产环境使用前进行充分测试。