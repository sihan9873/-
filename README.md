当前工作区为只读，无法直接写入 `README.md`。以下内容可直接保存为项目根目录的 `README.md`：

```md
# Post

基于 Go 与 Gin 实现的轻量级新闻发布 Web 应用，提供用户注册、登录、JWT Cookie 身份认证、新闻发布与管理，以及 Prometheus 指标暴露能力。

> 适合作为 Go Web 开发、Gin 路由、中间件、GORM、JWT 认证与基础监控集成的学习或原型项目。

## 功能特性

- 用户注册与登录
- 基于 JWT 的 Cookie 身份认证
- 修改密码
- 新闻发布、查看、编辑与软删除
- 新闻作者权限校验
- MySQL 数据持久化（GORM）
- Prometheus 请求次数与耗时指标
- 应用日志与数据库 SQL 日志
- 定时检测数据库连接状态
- 附带 Session、双 Token、SSO 等认证示例代码

## 技术栈

| 类别 | 技术 |
| --- | --- |
| 语言 | Go 1.25+ |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | MySQL |
| 配置管理 | Viper |
| 认证 | JWT（HS256） |
| 监控 | Prometheus |
| 定时任务 | robfig/cron |
| 日志 | slog、file-rotatelogs |

## 项目结构

```text
.
├── conf/                   # 数据库与 JWT 配置
├── database/
│   ├── create_table.sql     # 数据库初始化脚本
│   ├── gorm/               # GORM 数据访问层
│   └── model/              # 数据库模型
├── handler/
│   ├── gin/                # HTTP 处理器、中间件与指标
│   └── model/              # 请求参数模型
├── login/                  # Session、SSO、双 Token 示例
├── util/                   # JWT、配置、日志、参数校验工具
├── views/
│   ├── css/                # 前端样式
│   ├── html/               # 页面模板
│   └── js/                 # 前端脚本
├── gin_main.go             # 主程序入口
├── go.mod                  # Go 模块定义
└── go.sum                  # 依赖校验文件
```

## 环境要求

- Go 1.25 或更高版本
- MySQL 5.7+ / 8.0+
- 可选：Prometheus（用于采集 `/metrics` 指标）
- 可选：Redis（当前主程序未使用；相关示例代码可按需启用）

## 快速开始

### 1. 克隆并进入项目

```bash
git clone <your-repository-url>
cd post
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 初始化数据库

使用具有建库、建用户和授权权限的 MySQL 账号执行：

```bash
mysql -u root -p < database/create_table.sql
```

初始化脚本会创建：

- `post` 数据库
- `tester` 数据库用户
- `user` 用户表
- `news` 新闻表

### 4. 配置数据库与 JWT

编辑 `conf/db.yaml`：

```yaml
post:
  host: localhost
  port: 3306
  user: tester
  pass: your-strong-password
  log: post.db.log
```

编辑 `conf/jwt.yaml`：

```yaml
secret: replace-with-a-long-random-secret
```

> 生产环境请通过环境变量、密钥管理服务或部署平台的 Secret 功能管理敏感配置，不要提交真实密码和 JWT 密钥。

### 5. 启动服务

```bash
go run gin_main.go
```

服务默认监听：

```text
http://localhost:5678
```

请使用 `localhost` 访问，不要使用 `127.0.0.1`。当前认证 Cookie 的 Domain 固定为 `localhost`。

## 页面入口

| 地址 | 说明 |
| --- | --- |
| `/login` | 登录页 |
| `/regist` | 注册页 |
| `/modify_pass` | 修改密码页 |
| `/news/issue` | 新闻发布页 |
| `/news/:id` | 新闻详情页 |
| `/metrics` | Prometheus 指标端点 |

## HTTP 接口

| 方法 | 路径 | 认证 | 说明 |
| --- | --- | --- | --- |
| `POST` | `/regist/submit` | 否 | 注册用户 |
| `POST` | `/login/submit` | 否 | 登录并写入 JWT Cookie |
| `GET` | `/logout` | 否 | 退出登录 |
| `GET` | `/user` | 否 | 获取当前登录用户信息 |
| `POST` | `/modify_pass/submit` | 是 | 修改密码 |
| `POST` | `/news/issue/submit` | 是 | 发布新闻 |
| `GET` | `/news/:id` | 否 | 查看新闻详情 |
| `GET` | `/news/belong?id=:id` | 否 | 判断当前用户是否为新闻作者 |
| `GET` | `/news/delete/:id` | 是 | 删除新闻（软删除） |
| `POST` | `/news/update` | 是 | 更新新闻 |
| `GET` | `/metrics` | 否 | Prometheus 监控指标 |

### 请求参数

用户注册与登录：

```text
name=<用户名>
pass=<32 位 MD5 值>
```

发布新闻：

```text
title=<标题>
content=<正文>
```

修改新闻：

```text
id=<新闻 ID>
title=<标题>
content=<正文>
```

## 监控

应用通过 Prometheus 暴露以下指标：

- `request_counter`：按服务和接口维度统计请求次数
- `request_timer`：按服务和接口维度记录最近一次请求耗时（毫秒）

Prometheus 抓取配置示例：

```yaml
scrape_configs:
  - job_name: post
    static_configs:
      - targets:
          - localhost:5678
```

## 日志

日志默认输出到 `log/` 目录：

- `post.log`：应用日志
- `post.db.log`：GORM / SQL 日志

## 测试

执行全部测试：

```bash
go test ./...
```

当前 `database/gorm` 下的测试会连接实际 MySQL 数据库，并依赖其中的数据状态；重复执行时可能因测试用户已存在或密码已被修改而失败。建议为测试使用独立数据库，并在测试前后准备、清理固定数据。

## 安全注意事项

当前项目主要用于学习和原型开发。投入生产前，建议至少完成以下改造：

- 不要将数据库密码和 JWT 密钥提交到版本库。
- 使用 HTTPS，并将认证 Cookie 的 `Secure` 属性设为 `true`。
- 使用 `SameSite` Cookie 策略降低 CSRF 风险。
- 不要依赖前端 MD5 作为密码保护方案；应在服务端使用 bcrypt、argon2 等专用密码哈希算法。
- 退出登录时应清除实际使用的 JWT Cookie。
- 限制跨域、增加请求限流、审计日志和统一错误处理。
- 为数据库操作、登录与新闻管理补充独立且可重复执行的自动化测试。

## 许可证

当前仓库未包含许可证文件。开源发布前，建议根据使用场景添加 `MIT`、`Apache-2.0` 或其他适用许可证。

## 贡献

欢迎通过 Issue 和 Pull Request 提交问题、建议与改进。

提交前建议执行：

```bash
gofmt -w .
go test ./...
```
```