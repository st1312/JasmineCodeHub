# 商家客户一体化管理系统

Go + PostgreSQL + Vue3 全栈记账管理系统，支持商家端（全部管理权限）和客户端（查询账单）两种角色。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端框架 | Go 1.21 + Gin |
| ORM | GORM + PostgreSQL |
| 认证 | JWT (golang-jwt/v5) + bcrypt |
| 前端 | Vue3 + Vite + Pinia + Vue Router |
| UI | Vant 4（移动优先） |
| 部署 | Docker + docker-compose |

## 快速开始（Docker）

```bash
# 1. 克隆项目
cd accounting-treasure

# 2. 启动全部服务（PostgreSQL + 后端 + 前端）
docker-compose up -d

# 3. 访问
# 前端：http://localhost
# 后端 API：http://localhost:8080
```

## 测试账号

| 角色 | 用户名 | 密码 |
|------|--------|------|
| 商家管理员 | admin | 123456 |
| 测试客户 | 13800138000 | 123456 |

## 手动开发运行

### 前提条件

- Go 1.21+
- Node.js 18+
- PostgreSQL 15+

### 1. 数据库

```bash
# 创建数据库
psql -U postgres -c "CREATE DATABASE accounting;"

# 执行初始化脚本（可选，GORM AutoMigrate 会自动建表）
psql -U postgres -d accounting -f backend/sql/init.sql
```

### 2. 后端

```bash
cd backend
cp .env.example .env        # 按需修改
go mod tidy
go run main.go
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| DB_HOST | localhost | 数据库主机 |
| DB_PORT | 5432 | 数据库端口 |
| DB_USER | postgres | 数据库用户 |
| DB_PASSWORD | postgres | 数据库密码 |
| DB_NAME | accounting | 数据库名称 |
| JWT_SECRET | (内置) | JWT 签名密钥 |
| SERVER_PORT | 8080 | 服务端口 |

### 3. 前端

```bash
cd frontend
npm install
npm run dev
```

浏览器打开 `http://localhost:3000`，开发代理已配置 `/api` → `http://localhost:8080`。

## 项目结构

```
accounting-treasure/
├── docker-compose.yml             # Docker 编排
├── README.md
├── backend/
│   ├── Dockerfile
│   ├── main.go                    # 入口
│   ├── go.mod
│   ├── config/
│   │   └── config.go              # 配置管理
│   ├── database/
│   │   └── database.go            # 数据库连接 & 迁移 & 种子数据
│   ├── models/
│   │   └── models.go              # 数据模型 & DTO
│   ├── middleware/
│   │   └── auth.go                # JWT 认证 & 角色校验中间件
│   ├── handlers/
│   │   ├── auth.go                # 登录
│   │   ├── product.go             # 商品 CRUD
│   │   ├── customer.go            # 客户 CRUD & 月度统计
│   │   ├── transaction.go         # 交易 & 清账
│   │   ├── supplier.go            # 供货商 & 报价
│   │   └── customer_api.go        # 客户端 API
│   ├── router/
│   │   └── router.go              # 路由注册
│   └── sql/
│       └── init.sql               # 数据库初始化脚本
└── frontend/
    ├── Dockerfile
    ├── nginx.conf
    ├── index.html
    ├── package.json
    ├── vite.config.js
    └── src/
        ├── main.js
        ├── App.vue
        ├── utils/api.js            # Axios 封装
        ├── stores/auth.js          # Pinia 认证状态
        ├── router/index.js         # 路由 & 守卫
        ├── styles/global.css
        └── views/
            ├── Login.vue
            ├── merchant/
            │   ├── Layout.vue
            │   ├── Home.vue
            │   ├── Products.vue
            │   ├── Customers.vue
            │   ├── CustomerDetail.vue
            │   ├── Suppliers.vue
            │   ├── SupplierDetail.vue
            │   └── Profile.vue
            └── customer/
                ├── Layout.vue
                ├── Home.vue
                └── Profile.vue
```

## API 总览

### 公共

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/login | 登录 |

### 商家端（需要 Bearer Token + role=merchant）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/products | 商品分页搜索 |
| GET | /api/v1/products/:id | 商品详情 |
| POST | /api/v1/products | 添加商品 |
| PUT | /api/v1/products/:id | 更新商品 |
| DELETE | /api/v1/products/:id | 删除商品 |
| GET | /api/v1/products/:id/best-supplier | 最优报价 |
| GET | /api/v1/customers | 客户分页搜索 |
| GET | /api/v1/customers/:id | 客户详情 |
| POST | /api/v1/customers | 添加客户 |
| PUT | /api/v1/customers/:id | 更新客户 |
| DELETE | /api/v1/customers/:id | 删除客户 |
| POST | /api/v1/customers/:id/create-account | 开通登录 |
| GET | /api/v1/customers/:id/monthly-summary | 月度统计 |
| GET | /api/v1/transactions | 交易查询 |
| POST | /api/v1/transactions | 添加交易 |
| PUT | /api/v1/transactions/:id/settle | 单笔清账 |
| POST | /api/v1/transactions/batch-settle | 批量清账 |
| GET | /api/v1/suppliers | 供货商分页 |
| POST | /api/v1/suppliers | 添加供货商 |
| PUT | /api/v1/suppliers/:id | 更新供货商 |
| DELETE | /api/v1/suppliers/:id | 删除供货商 |
| GET | /api/v1/supplier-products | 报价列表 |
| POST | /api/v1/supplier-products | 录入报价 |
| PUT | /api/v1/supplier-products/:id | 更新报价 |
| DELETE | /api/v1/supplier-products/:id | 删除报价 |

### 客户端（需要 Bearer Token + role=customer）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/customer/profile | 个人信息 |
| GET | /api/v1/customer/transactions | 交易查询 |
| GET | /api/v1/customer/monthly-summary | 月度统计 |
| PUT | /api/v1/customer/change-password | 修改密码 |

## 数据库表

| 表 | 说明 |
|------|------|
| users | 统一用户表（商户员工/客户登录） |
| customers | 客户详细信息 |
| products | 商品（名称、单位、进价、售价、库存） |
| transactions | 交易流水（数量、单价、总额、清账状态） |
| suppliers | 供货商 |
| supplier_products | 供货商报价 |

## 角色权限

- **merchant**：商家管理员，拥有全部数据的增删改查权限
- **customer**：客户，只能查看自己的交易记录和月度统计，可修改密码
