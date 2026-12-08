# REI 学习工作台

Vue 3 + TypeScript 前端，Go/Gin + MySQL 后端，Node.js AI 流式服务。支持登录、笔记管理与语义检索、WebSocket 公共聊天和 AI 对话。GitHub 用来托管源码，线上运行需要部署 Go、Node.js 和 MySQL 服务。

## 1. 准备运行环境

需要 Go 1.25 或以上、Node.js 22.18 或以上、pnpm 10、MySQL。以下命令默认从仓库根目录开始。

## 2. 创建 MySQL 数据库和应用账号

以数据库管理员身份执行。先把示例密码换成自己的密码，再在新库里导入一次根目录的 `mysql.sql`。

```sql
CREATE DATABASE rei CHARACTER SET utf8mb4;
CREATE USER 'rei_app'@'127.0.0.1' IDENTIFIED BY 'YOUR_DB_PASSWORD';
GRANT SELECT, INSERT, UPDATE, DELETE ON rei.* TO 'rei_app'@'127.0.0.1';
```

```bash
mysql -u root -p rei < mysql.sql
```

Ubuntu 若使用系统管理员认证，可以改用 `sudo mysql rei < mysql.sql`。

## 3. 配置密钥

从 `back/config.example.json` 复制一份为 `back/config.json`。Go 从工作目录读取它，Node.js 从 `ai.ts` 所在目录向上一层读取同一份文件。

| 字段 | 填写内容 |
| --- | --- |
| `mysql_dsn` | 项目的 MySQL 连接串。保留 `parseTime=true`。 |
| `jwt_secret` | 随机签名密钥，至少 32 字节。Linux 可用 `openssl rand -hex 32` 生成。 |
| `embedding_api_key` | 硅基流动 API Key。 |
| `deepseek_api_key` | DeepSeek API Key。 |
| `public_origin` | 本地开发可留空。部署时写完整网页来源，例如 `https://rei.example.com`，末尾省略斜杠。 |

`back/config.json` 已加入 Git 忽略规则。公开仓库提交模板，真实配置保存在各自的运行环境。Linux 上可执行 `chmod 600 back/config.json`，两个服务需以能读取该文件的用户运行。API 地址、模型名和后端监听端口仍由源代码定义。

## 4. 本地启动

开三个终端，分别从仓库根目录执行这些命令。

```bash
cd back
go run .
```

```bash
cd back/aiLLM
pnpm install --frozen-lockfile
pnpm start
```

```bash
cd front
pnpm install --frozen-lockfile
pnpm dev
```

浏览器打开 `http://127.0.0.1:5188`。Vite 将 `/api/` 转到 Go 的 `8091`，包括 WebSocket，`/ai/` 转到 Node.js 的 `3000`。

## 5. Ubuntu 服务器部署

1. 在 `front` 目录运行 `pnpm install --frozen-lockfile` 和 `pnpm build`，将 `dist/` 的内容复制到 `/var/www/rei/`。
2. 在 `back` 下运行 `go build -o rei-backend .`。用 systemd 启动该可执行文件，`WorkingDirectory` 设为服务器上的 `back` 绝对路径。
3. 在 `back/aiLLM` 安装生产依赖 `pnpm install --prod --frozen-lockfile`。用 systemd 启动 `node ai.ts`，`WorkingDirectory` 设为 `back/aiLLM` 的绝对路径，`ExecStart` 使用 `command -v node` 查到的绝对路径。
4. 参考 `deploy/nginx.conf` 给站点配置静态文件、Vue 路由回退、API、WebSocket 和 AI 流式代理。将其中的主机占位符换成实际域名或公网 IP。有共享站点时，将相应配置合并进现有站点。执行 `sudo nginx -t && sudo systemctl reload nginx`。
5. 对外提供 HTTPS 时，在 Nginx 配好证书，并将 `public_origin` 设置为实际 HTTPS 来源后重启 Go。浏览器会自动用 `wss://`。Go、Node.js 和 MySQL 继续监听服务器本机地址。
6. 打开发布地址。验证登录、笔记读写、公共聊天与 AI 对话。

## 演示范围

当前版本沿用原项目的登录和业务逻辑，适合在受控环境演示。开放给不受信任的访客前，需要补齐服务端账号归属校验、密码哈希以及 AI 接口的鉴权和调用限额。同一浏览器配置内的标签页共享登录 Cookie，双账号演示可使用普通窗口和无痕窗口。
