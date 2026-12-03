# GCP Compute Engine 公网测试部署指南

本指南适用于将 **PHPDTS-2D (`dts2d`)** 快速部署到 Google Cloud Platform (GCP) Compute Engine 虚拟机进行公网联机测试。

---

## 一、本机一键构建发布包（Windows）

在仓库根目录执行：

```powershell
powershell -ExecutionPolicy Bypass -File .\deploy\build-release.ps1
```

构建完成后会生成单一压缩包（约 25~30 MB，已排除 `legacy/` 与敏感运行数据）：
- `deploy/dist/dts2d-linux-amd64.tar.gz`

内含：
- `dts2d-server`（Linux amd64 纯 Go 静态二进制，零 CGO 依赖）
- `data/`（`server/data/` 地图、物品、NPC、配方配置）
- `web/`（编译后的 `client/dist/` 前端与 `/img/` 资源）
- `install-vm.sh`、`dts2d.service`、`dts2d.env.example`、`Caddyfile.example`

---

## 二、创建 GCP VM 与防火墙规则

1. **预算告警（强烈建议先设）**
   - 在 GCP Console 打开 **Billing → Budgets & alerts**，设置例如 `\$20` / `\$50` 邮件告警。
2. **创建虚拟机（Compute Engine → VM instances）**
   - **Region**：优先 `asia-east1`（台湾彰化）或 `asia-east2`（香港）
   - **Machine type**：
     - 5~25 人功能测试：`e2-small`（2 vCPU / 2 GB RAM）或 `e2-medium`（2 vCPU / 4 GB RAM）
     - 50~100 人压测：临时切 `n2-standard-2` 或 `c3-standard-4`
   - **Boot disk**：Ubuntu 24.04 LTS，`20 GB` Balanced persistent disk
   - **Firewall**：勾选 **Allow HTTP traffic**（放行 TCP 80）和 **Allow HTTPS traffic**（放行 TCP 443）
   - **Networking → Network Service Tiers**：测试优先用默认 **Premium**（延迟更稳）；若想大幅省测试出站费用且可接受波动，可切 **Standard**（每月送 200 GiB 出站）。

也可以直接在 Cloud Shell 用一条命令建机：
```bash
gcloud compute instances create dts2d-test \
  --zone=asia-east1-b \
  --machine-type=e2-small \
  --image-family=ubuntu-2404-lts-amd64 \
  --image-project=ubuntu-os-cloud \
  --boot-disk-size=20GB \
  --tags=http-server,https-server
```

---

## 三、上传并安装启动

### 方式 A：直接通过 GCP 浏览器 SSH 上传（零配置最省事）
1. 在 VM 列表点击 **SSH** 打开浏览器终端，点右上角齿轮 → **Upload file**，上传 `dts2d-linux-amd64.tar.gz`。
2. 在 SSH 终端执行：

```bash
mkdir -p /tmp/dts2d-release
tar -xzf ~/dts2d-linux-amd64.tar.gz -C /tmp/dts2d-release
```

#### 选项 1：无域名纯 IP 快速裸测（监听 `:80`）
```bash
sudo bash /tmp/dts2d-release/install-vm.sh --bare-http
```
完成后直接浏览器访问 `http://<VM公网IP>` 即可开始测试！

#### 选项 2：有域名 + Caddy 自动 HTTPS / `wss://`（推荐公测）
先把域名的 `A` 记录解析到 VM 公网 IP，等待生效后执行：
```bash
sudo bash /tmp/dts2d-release/install-vm.sh --domain play.your-domain.com
```
完成后直接访问 `https://play.your-domain.com`，Caddy 会自动签发 Let's Encrypt 证书并转发 `wss://`。

### 方式 B：用 `scp` 上传（如本机已配置 SSH 公钥）
```powershell
scp .\deploy\dist\dts2d-linux-amd64.tar.gz <USER>@<VM_IP>:~/
```

---

## 四、上线后验收与常用运维命令

1. **查看服务状态与启动日志**（确认看到 `WS config: compression=context writeTimeout=5s` 且无 `ephemeral secret` 警告）：
   ```bash
   sudo systemctl status dts2d
   sudo journalctl -u dts2d -n 50 --no-pager
   ```
2. **验证传输压缩与缓存头**：
   - 打开 Chrome DevTools → Network：
     - 勾选 `WS` 查看 `/ws` 响应头，确认包含 `Sec-WebSocket-Extensions: permessage-deflate`
     - 查看 `/assets/index-*.js` 响应头，确认 `Content-Encoding: gzip` 且 `Cache-Control: public, max-age=31536000, immutable`
3. **后续增量升级**：
   - 本机重新跑 `.\deploy\build-release.ps1` 并上传新的 `dts2d-linux-amd64.tar.gz`，重新解压执行 `install-vm.sh` 即可。
   - **注意**：脚本会自动保留 `/opt/dts2d/dts2d.db` 账号战绩库和 `/opt/dts2d/dts2d.env` 密钥，同时先备份旧 `data/` 到 `/opt/dts2d/backups/`。如果你在服务器上的「开发者工坊」直接改过地图或掉落配置不想被安装包覆盖，升级时请追加 `--keep-data`：
     ```bash
     sudo bash /tmp/dts2d-release/install-vm.sh --keep-data
     ```
