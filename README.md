# 租房管理系统

一个完整的租房管理系统，包含房源管理、租客管理、合同管理、账单管理、维修工单和收支统计功能。

## 技术栈

- **前端**: Svelte + Vite
- **后端**: Go + Gin
- **数据库**: PostgreSQL
- **部署**: Docker Compose

## 功能特性

### 1. 房源总览
- 卡片式展示各房间状态
- 统计总房间数、已出租、空置、维修中数量
- 显示每个房间的基本信息和当前租客

### 2. 房间管理
- 房间状态管理（空置/已出租/维修中）
- 房间基础信息配置（面积、朝向、独立卫浴、家具清单、基础月租）
- 房源关联

### 3. 租客档案
- 租客基本信息（身份证、手机号、紧急联系人、工作单位）
- 租住历史记录
- 当前租住房间展示

### 4. 合同管理
- 合同起止日期、月租、押金、付款周期
- 合同状态管理（待签署/生效中/已到期/已退租/已续签）
- 合同续签功能（关联原合同）
- 到期提醒（30天/15天/7天）
- 退租押金计算

### 5. 账单管理
- 自动生成周期租金账单
- 水电费计算（支持阶梯水价电价）
- 物业费按面积分摊
- 月中入住/退租按天折算
- 账单状态（待支付/已支付/逾期/部分支付）
- 滞纳金计算（可配置比例和上限）
- 批量标记已支付
- 导出Excel功能

### 6. 维修工单
- 租客提交报修（问题描述+照片上传）
- 房东确认安排维修
- 维修状态跟踪（已提交/已确认/维修中/已完成/已关闭）
- 维修费用租客承担关联到押金扣除

### 7. 收支统计
- 总收入/总支出/净收益
- 空置率/平均租金/收租率
- 按月/季度/年度统计
- 图表展示收支趋势

## 快速开始

### 使用 Docker Compose 启动

```bash
# 克隆项目
cd rent-manage

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

### 访问地址

- 前端管理界面: http://localhost:5173
- 后端API: http://localhost:8080
- 数据库: localhost:5432

### 数据库配置

默认数据库配置（可在 `.env` 文件中修改）:
- 数据库名: `rentmanage`
- 用户名: `rentuser`
- 密码: `rentpass123`

## 项目结构

```
rent-manage/
├── docker-compose.yml      # Docker Compose 配置
├── .env                    # 环境变量配置
├── .env.example            # 环境变量示例
├── backend/                # 后端服务
│   ├── Dockerfile
│   ├── go.mod
│   ├── main.go            # 主入口
│   ├── config/            # 配置文件
│   ├── handlers/          # API处理器
│   ├── models/            # 数据模型
│   └── database/          # 数据库初始化脚本
└── frontend/              # 前端应用
    ├── Dockerfile
    ├── package.json
    ├── vite.config.js
    ├── index.html
    └── src/
        ├── main.js        # 前端入口
        ├── App.svelte     # 主组件
        ├── api.js         # API封装
        └── pages/         # 页面组件
```

## API 接口

### 房源
- `GET /api/properties` - 获取房源列表
- `POST /api/properties` - 创建房源
- `PUT /api/properties/:id` - 更新房源
- `DELETE /api/properties/:id` - 删除房源

### 房间
- `GET /api/rooms` - 获取房间列表
- `POST /api/rooms` - 创建房间
- `PUT /api/rooms/:id` - 更新房间

### 租客
- `GET /api/tenants` - 获取租客列表
- `POST /api/tenants` - 创建租客
- `PUT /api/tenants/:id` - 更新租客

### 合同
- `GET /api/contracts` - 获取合同列表
- `POST /api/contracts` - 创建合同
- `PUT /api/contracts/:id` - 更新合同

### 账单
- `GET /api/bills` - 获取账单列表
- `POST /api/bills` - 创建账单
- `POST /api/bills/:id/pay` - 账单支付
- `GET /api/bills/:id/payments` - 获取账单支付记录

### 维修工单
- `GET /api/repair-tickets` - 获取工单列表
- `POST /api/repair-tickets` - 创建工单
- `PUT /api/repair-tickets/:id` - 更新工单

### 统计
- `GET /api/statistics` - 获取统计数据
- `GET /api/monthly-stats` - 获取月度统计
- `GET /api/expenses` - 获取支出列表
- `POST /api/expenses` - 创建支出

## 开发说明

### 后端开发

```bash
cd backend
go mod download
go run main.go
```

### 前端开发

```bash
cd frontend
npm install
npm run dev
```

## 数据库设计

主要数据表:
- `properties` - 房源表
- `rooms` - 房间表
- `tenants` - 租客表
- `contracts` - 合同表
- `bills` - 账单表
- `bill_payments` - 账单支付记录表
- `expenses` - 支出表
- `repair_tickets` - 维修工单表
- `repair_photos` - 维修照片表
- `utility_pricing` - 水电定价配置表

## 许可证

MIT
