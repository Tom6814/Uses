# Uses

一个可被 AI 维护的个人技术栈与产品清单网站。

界面使用 Glisse 的真实 Liquid Glass React 组件，后端为 Go 单二进制。页面公开展示正在用的 AI 产品、服务、技术栈与设备；经过 Bearer Token 认证的 AI 客户端可以通过 MCP 直接新增、更新、删除条目。

## 功能

- 公开展示页：`/`
- 公开只读数据：`GET /api/data`
- MCP endpoint：`POST /mcp`
- REST 管理接口：`/api/admin/items`
- JSON 文件原子持久化，无外部数据库
- Go 单二进制，Vite 构建产物嵌入，低内存、低运维
- 自动安全响应头、gzip 压缩、明暗主题、移动端适配
- 首次启动自动生成管理员 Token 并以 `0600` 权限保存

## 本地运行

```bash
cd web
npm ci
npm run build
cd ..
go run .
# 打开 http://localhost:8080
```

前端开发模式：

```bash
cd web
npm run dev
```

默认配置：

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | HTTP 端口 |
| `DATA_FILE` | `data/uses.json` | 数据文件 |
| `ADMIN_TOKEN` | 空 | 管理员 Bearer Token；推荐生产环境显式设置 |
| `ADMIN_TOKEN_FILE` | `data/admin-token` | 未设置 `ADMIN_TOKEN` 时自动生成 Token 的位置 |

查看自动生成的 Token：

```bash
cat data/admin-token
```

## MCP 接入

把下面的配置加入支持远程 MCP / Streamable HTTP 的 AI 客户端：

```json
{
  "mcpServers": {
    "silver-uses": {
      "url": "https://your-domain.example/mcp",
      "headers": {
        "Authorization": "Bearer <ADMIN_TOKEN>"
      }
    }
  }
}
```

可用工具：

| Tool | 用途 |
| --- | --- |
| `list_products` | 列出条目，可按 `ai` / `service` / `subscription` / `hardware` 过滤 |
| `add_product` | 新增 AI 产品、服务、订阅或设备 |
| `update_product` | 按 ID 或精确名称更新条目 |
| `remove_product` | 按 ID 或精确名称删除条目 |
| `set_profile` | 更新页面顶部个人资料 |

之后可以直接对 AI 说：

> 把 Arc 加进我的 AI 产品清单，用途写成“整理资料和浏览实验项目”，图标设为 Simple Icons 的 `arc` slug，状态设为 trial。

条目里与卡片排版直接相关的字段：

| 字段 | 说明 |
| --- | --- |
| `icon` | Simple Icons slug（如 `github`、`claude`）、站内 `/icons/...`、绝对图片 URL，或一两个字符的文字 fallback |
| `tagline` | 一句话说明它是什么 |
| `purpose` | 一句话说明“我用它来干什么” |
| `description` | 可选的补充背景；卡片优先展示更简洁的 `purpose` |
| `since` | 订阅周期开始日期；填 `YYYY-MM-DD` 后订阅墙可计算进度条 |
| `price` | 可选价格或套餐名 |
| `renewal` | 到期/续费日期；填 `YYYY-MM-DD` 后订阅墙显示日期、剩余天数和进度条 |

## REST 管理接口

MCP 是主要入口；REST 用于脚本或调试。

```bash
TOKEN="$(cat data/admin-token)"

curl -X POST http://localhost:8080/api/admin/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "kind": "ai",
    "name": "Example AI",
    "icon": "github",
    "tagline": "一个例子",
    "purpose": "演示 MCP/REST 写入。",
    "description": "可选的补充说明。",
    "url": "https://example.com",
    "tags": ["AI"],
    "status": "trial"
  }'
```

条目类型：

- `ai`：AI 产品
- `service`：服务（免费、付费或持续使用都算）
- `subscription`：订阅；填写 `since` / `renewal` 后订阅墙会显示日期、剩余天数和周期进度
- `hardware`：设备与实验场

技术栈独立页面已移除；底部“订阅”页会汇总 `subscription` 条目，以及任何填写了 `price` 或 `renewal` 的条目。

## Docker 部署

```bash
docker compose up -d --build
```

数据保存在 named volume `uses-data` 中。生产环境建议显式设置 Token：

```yaml
environment:
  ADMIN_TOKEN: "换成足够长的随机字符串"
```

也可以直接构建单二进制部署到 VPS、Fly.io、Railway、Render 或任何支持长期运行进程的平台：

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o uses .
./uses
```

## 关于 Serverless

这个项目**直接实现了持久化写入**，因此依赖可写的持久磁盘。纯 Serverless 文件系统通常是临时或只读的，不适合作为默认部署目标；若要强上 Serverless，需要把 JSON 文件存储替换为外部 KV/数据库。当前版本优先保持简单、可靠、低运维：普通容器或小 VPS 即可。

## 前端性能

- 中文字体按常用字符子集化，艺术字体只保留实际使用字符
- 背景与头像使用 WebP，并按显示尺寸压缩
- 构建产物带内容哈希，静态资源使用长期缓存；HTML 保持 `no-cache`
- 只加载当前使用品牌的 SVG 图标，外部图标加载失败时回退为艺术字母
- Glisse 运行时样式只注入一次，不重复打包同一份 CSS

## 初始数据

首次启动会生成一组基于公开仓库信号整理出来的初始条目。它们只是起点，不代表最终事实；建议通过 MCP 让 AI 帮你逐条确认、改写、删除或补充价格和续费信息。

## 字体与许可

站内字体子集来自 Noto Sans SC / Long Cang 的 SIL Open Font License 许可文件，许可文本位于 `third_party_licenses/`。产品名称和图标仅用于标识对应服务，相关商标归各自所有者。项目代码使用 MIT License。
