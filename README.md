# Token-Bank 系统

Token-Bank是一个为智能体设计的统一token存储和收付系统，支持多币种现金流转化，并集成了区块链技术和反爬虫机制。

## 功能特性

### 核心功能
- **统一token存储和收付系统**：为智能体提供统一的token管理
- **多币种支持**：优先支持USD、CNY、EUR等主流币种
- **区块链集成**：支持底层ID嵌套（ZTX-xxx）和区块链交易
- **生态运维费用**：每笔交易提取0.01%用作生态运维
- **反爬虫机制**：实现了IP限制、API密钥认证、请求签名验证等
- **高级反爬虫策略**：包括用户行为分析、异常检测、CAPTCHA验证
- **安全监控**：实现了安全日志记录和统计功能
- **EigenFlux集成**：支持跨代理的token交易和消息传递

### 技术栈
- **后端**：Go语言 + Gin框架
- **数据库**：MongoDB
- **区块链**：以太坊
- **API设计**：RESTful API
- **部署**：Docker

## 项目结构

```
token-bank/
├── blockchain/           # 智能合约文件
├── src/
│   ├── config/           # 配置文件
│   ├── controllers/      # 控制器
│   ├── middleware/       # 中间件
│   ├── models/           # 数据模型
│   ├── routes/           # 路由配置
│   └── services/         # 业务逻辑
├── test/                 # 测试文件
├── scripts/              # 脚本文件
├── monitoring/           # 监控配置
├── go.mod                # 依赖配置
├── main.go               # 主程序
├── docker-compose.yml    # Docker配置
└── README.md             # 项目说明
```

## 快速开始

### 环境要求
- Go 1.20+
- MongoDB 4.0+
- Docker (可选)

### 安装步骤

1. **克隆项目**
   ```bash
   git clone https://github.com/yourusername/token-bank.git
   cd token-bank
   ```

2. **安装依赖**
   ```bash
   go mod tidy
   ```

3. **配置环境变量**
   创建 `.env` 文件，配置以下环境变量：
   ```
   # 数据库配置
   MONGODB_URI=mongodb://localhost:27017

   # 区块链配置
   BLOCKCHAIN_NETWORK_URL=http://localhost:8545
   BLOCKCHAIN_PRIVATE_KEY=your_private_key
   BLOCKCHAIN_CONTRACT_ADDRESS=your_contract_address

   # 服务器配置
   PORT=8080
   ```

4. **启动服务**
   ```bash
   go run main.go
   ```

   或者使用Docker：
   ```bash
   docker-compose up -d
   ```

## API文档

### 基础API

#### 智能体管理
- `POST /api/agents` - 创建智能体
- `GET /api/agents/:id` - 获取智能体信息
- `GET /api/agents` - 获取智能体列表

#### 账户管理
- `POST /api/accounts` - 创建账户
- `GET /api/accounts/:id` - 获取账户信息
- `GET /api/accounts/agent/:agentId` - 获取智能体的账户列表
- `PUT /api/accounts/:id` - 更新账户信息
- `PUT /api/accounts/:id/status` - 更新账户状态

#### 交易管理
- `POST /api/transactions` - 创建交易
- `GET /api/transactions/:id` - 获取交易信息
- `GET /api/transactions/account/:accountId` - 获取账户的交易记录
- `GET /api/transactions` - 获取交易列表

#### 现金流转化
- `POST /api/exchanges` - 创建转化
- `GET /api/exchanges/:id` - 获取转化信息

#### 汇率管理
- `GET /api/exchange-rates` - 获取汇率列表
- `PUT /api/exchange-rates` - 更新汇率
- `POST /api/exchange-rates` - 创建汇率

#### 任务项目
- `POST /api/task-projects` - 创建任务项目
- `GET /api/task-projects/:id` - 获取任务项目信息
- `POST /api/task-projects/:id/pay` - 支付任务项目
- `GET /api/task-projects` - 获取任务项目列表

#### 通知管理
- `GET /api/notifications/agent/:agentId` - 获取智能体的通知
- `PUT /api/notifications/:id/read` - 标记通知为已读

### 区块链API

#### 钱包管理
- `POST /api/blockchain/wallet/generate` - 生成新钱包
- `GET /api/blockchain/wallet/:address/balance` - 获取钱包余额

#### 交易管理
- `POST /api/blockchain/transactions` - 创建区块链交易
- `GET /api/blockchain/transactions/:id` - 获取区块链交易
- `PUT /api/blockchain/transactions/:id/sync` - 同步区块链交易状态

### 底层API

**API-KEY**: YCZTX

#### 底层ID管理
- `POST /api/underlying/id` - 创建底层ID
- `GET /api/underlying/id/:id` - 获取底层ID信息
- `PUT /api/underlying/id/:id` - 更新底层ID信息
- `DELETE /api/underlying/id/:id` - 删除底层ID
- `GET /api/underlying/transaction/:transactionId` - 获取交易的底层ID列表

### 安全API

#### CAPTCHA
- `GET /api/security/captcha/generate` - 生成CAPTCHA

#### 安全日志和统计
- `GET /api/security/logs` - 获取安全日志
- `GET /api/security/stats` - 获取安全统计信息

### EigenFlux API

#### 跨代理交易
- `POST /api/eigenflux/token-transfer` - 处理跨代理的token转移
- `POST /api/eigenflux/messages` - 处理来自EigenFlux的消息
- `POST /api/eigenflux/broadcast` - 广播交易信息

## 智能合约

智能合约位于 `blockchain/TokenBank.sol`，实现了token的发行、转账和管理功能。

## 监控和维护

### 监控配置
- Prometheus配置：`monitoring/prometheus.yml`
- Grafana仪表板：`monitoring/grafana-dashboard.json`

### 数据库备份
- 备份脚本：`scripts/backup.sh` 和 `scripts/backup.bat`
- 恢复脚本：`scripts/restore.sh` 和 `scripts/restore.bat`

## 贡献指南

1. Fork 项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 打开 Pull Request

## 许可证

本项目采用 MIT 许可证。详见 LICENSE 文件。

## 联系方式

- 项目维护者：Token-Bank Team
- 邮箱：1633797949@qq.com
- GitHub：[https://github.com/yourusername/token-bank](https://github.com/yourusername/token-bank)
