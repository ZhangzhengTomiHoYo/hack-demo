# 部署到腾讯云 Ubuntu（gamepulse.chat / team / v1）

## 服务器现状速记

| 资源 | 端口 / 路径 | 不可动 |
|------|-------------|--------|
| nginx 80/443 | 已配 gamepulse.chat 的 HTTPS | ✓ 复用 |
| GamePulse Go 后端 | 127.0.0.1:**8080** | ❌ 不可占用 |
| GamePulse 前端 | /var/www/gamepulse | ❌ 不可动 |
| PostgreSQL | 127.0.0.1:5432 | ❌ |
| Redis | 127.0.0.1:6379 | ❌ |
| MinIO API / Console | 127.0.0.1:9000 / 9001 | ❌ |
| **黑客松后端（本项目）** | 127.0.0.1:**8090** | ✅ 选这个 |
| **黑客松前端（本项目）** | /var/www/hackathon-demo | ✅ |

腾讯云防火墙仅开 22/80/443。我们的 8090 只绑 127.0.0.1，**根本不需要开防火墙端口**。

---

## 一次性准备

```bash
# 服务器上：安装 docker（如未装）
sudo apt-get update
sudo apt-get install -y docker.io docker-compose-plugin
sudo systemctl enable --now docker
sudo usermod -aG docker $USER  # 之后 docker 命令免 sudo

# 服务器上：安装 Node（用于本地构建前端）
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt-get install -y nodejs

# 验证
docker --version
docker compose version
node --version
```

---

## 部署流程（每次更新代码）

```bash
# 1) 拉代码
cd /opt
sudo git clone https://github.com/<你>/<repo>.git hackathon-team-v1
# 后续更新只需：cd /opt/hackathon-team-v1 && sudo git pull
cd /opt/hackathon-team-v1

# 2) 配置 .env（首次需要，主要是 cmd/prepare 用；runtime 不需要）
sudo cp .env.example .env
sudo nano .env   # 填 OPENAI_API_KEY（可不填，runtime 用不到）

# 3) 起后端容器
sudo docker compose up -d --build
sudo docker compose ps
sudo docker compose logs --tail 50 hackathon-backend

# 自检：本地 curl 后端
curl http://127.0.0.1:8090/healthz       # → ok
curl http://127.0.0.1:8090/api/feed | head -c 200

# 4) 构建前端（产物在 frontend/dist）
cd frontend
sudo npm ci
sudo npm run build
# Vite 自动读取 .env.production：VITE_BASE_PATH=/team/v1/，VITE_API_BASE_URL=/team/v1/api
# 检查产物
grep "/team/v1/" dist/index.html  # 应该看到 /team/v1/assets/index-xxx.js
cd ..

# 5) 投放到 nginx 服务的目录
sudo mkdir -p /var/www/hackathon-demo
sudo rsync -av --delete frontend/dist/ /var/www/hackathon-demo/
sudo chown -R www-data:www-data /var/www/hackathon-demo  # 或者保持当前 owner

# 6) 接 nginx
# 把 deploy/nginx-team-v1.conf 内容贴进现有 sites-available/gamepulse.chat 的 443 server block 内
# 或者用 include：
sudo cp deploy/nginx-team-v1.conf /etc/nginx/snippets/team-v1.conf
# 在 sites-available/gamepulse.chat 的 443 server { ... } 里加一行：
#   include /etc/nginx/snippets/team-v1.conf;
sudo nginx -t
sudo systemctl reload nginx
```

---

## 验证（线上）

```bash
# 静态前端
curl -I https://gamepulse.chat/team/v1/
# 期望: HTTP/2 200, content-type: text/html

# API
curl https://gamepulse.chat/team/v1/api/feed
# 期望: {"items":[{"id":"feed-doupo",...}]}

# 视频源（HTTP Range 拖动）
curl -I https://gamepulse.chat/team/v1/api/video/%E6%96%97%E7%A0%B4%E8%8B%8D%E7%A9%B9.mp4
# 期望: HTTP/2 200, accept-ranges: bytes, content-length: 5448697

# 一张预生成图片
curl -I https://gamepulse.chat/team/v1/api/media/01-doupo/image/preset_01_s1.png
# 期望: HTTP/2 200, content-type: image/png

# 浏览器
open https://gamepulse.chat/team/v1/
# 或手机扫码二维码（https://qr.api/?url=...）
```

---

## 常见故障

| 现象 | 原因 | 修复 |
|------|------|------|
| `/team/v1/` 返回 404 | nginx try_files 没生效 / `/var/www/hackathon-demo/` 路径不对 | `ls -la /var/www/hackathon-demo/`，确认有 index.html |
| `/team/v1/api/feed` 502 Bad Gateway | 容器没起 / 没绑 127.0.0.1:8090 | `docker compose ps` 检查；`docker compose logs hackathon-backend` |
| 前端能加载但 API 404 | nginx location 块没 reload / 顺序问题 | `sudo nginx -t && sudo systemctl reload nginx` |
| `index.html` 里 path 是 `/assets/...` 不是 `/team/v1/assets/...` | 构建时 `VITE_BASE_PATH` 没生效 | 确认 `frontend/.env.production` 存在且 `VITE_BASE_PATH=/team/v1/` |
| 网络请求 path 是 `/api/...` 不是 `/team/v1/api/...` | 构建时 `VITE_API_BASE_URL` 没生效 | 同上，检查 `.env.production` |
| 视频卡顿无法拖动 | nginx 没有 `proxy_buffering off` | 把 nginx-team-v1.conf 那段重新加全 |
| SSE 没事件 | nginx 缓冲 | 同上，关键三行：`proxy_buffering off`、`X-Accel-Buffering no`、`Connection ""` |

---

## 更新单点的最小操作

只改前端代码：

```bash
cd /opt/hackathon-team-v1
git pull
cd frontend && npm run build && cd ..
sudo rsync -av --delete frontend/dist/ /var/www/hackathon-demo/
```

只改后端代码：

```bash
cd /opt/hackathon-team-v1
git pull
docker compose up -d --build  # 自动重建 + 重启
docker compose logs --tail 50 hackathon-backend
```

只改 nginx 配置：

```bash
sudo nano /etc/nginx/snippets/team-v1.conf
sudo nginx -t && sudo systemctl reload nginx
```

---

## 卸载 / 还原

```bash
sudo docker compose -f /opt/hackathon-team-v1/docker-compose.yml down
sudo rm -rf /var/www/hackathon-demo
sudo rm /etc/nginx/snippets/team-v1.conf
# 在 sites-available/gamepulse.chat 删掉那行 include
sudo nginx -t && sudo systemctl reload nginx
```

GamePulse 完全不受影响。
