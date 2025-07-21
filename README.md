# DNSPod DDNS 客户端

一个用于自动更新 DNSPod DNS 记录的动态 DNS (DDNS) 客户端，支持 Windows 和 Linux 系统服务模式。

## 功能特性

- 🔄 自动获取公网 IP 地址
- 📡 更新 DNSPod DNS A 记录
- ⏱️ 定时执行（每10分钟）
- 🖥️ 支持 Windows 服务
- 🐧 支持 Linux systemd 服务
- 🚀 轻量级，无额外依赖

## 环境变量配置

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| TENCENTCLOUD_SECRET_ID | 腾讯云 SecretId | 必填 |
| TENCENTCLOUD_SECRET_KEY | 腾讯云 SecretKey | 必填 |
| DOMAIN | 主域名（如 example.com） | 必填 |
| SUBDOMAIN | 子域名记录（如 www） | align |
| RECORD_LINE | 记录线路 | 默认 |
| TTL | TTL 秒数 | 600 |

## 编译

### Windows
```bash
go build -ldflags "-s -w" -o ddns.exe
```

### Linux
```bash
go build -ldflags "-s -w" -o dnspod-ddns
```

## 使用方法

### Windows 服务模式

```powershell
# 安装服务
.\ddns.exe install

# 启动服务
.\ddns.exe start

# 停止服务
.\ddns.exe stop

# 卸载服务
.\ddns.exe remove

# 调试模式运行
.\ddns.exe debug

# 直接运行（非服务模式）
.\ddns.exe
```

### Linux systemd 服务模式

```bash
# 安装服务（需要 root 权限）
sudo ./dnspod-ddns install

# 编辑服务配置文件，设置环境变量
sudo nano /etc/systemd/system/dnspod-ddns.service

# 启动服务
sudo ./dnspod-ddns start
# 或
sudo systemctl start dnspod-ddns

# 停止服务
sudo ./dnspod-ddns stop
# 或
sudo systemctl stop dnspod-ddns

# 查看服务状态
sudo systemctl status dnspod-ddns

# 查看服务日志
sudo journalctl -u dnspod-ddns -f

# 卸载服务
sudo ./dnspod-ddns remove

# 直接运行（非服务模式）
./dnspod-ddns
```

### Linux 服务配置

安装服务后，需要编辑 `/etc/systemd/system/dnspod-ddns.service` 文件，填入您的腾讯云凭证：

```ini
[Service]
# 环境变量 - 请修改为您的实际值
Environment="TENCENTCLOUD_SECRET_ID=您的SecretId"
Environment="TENCENTCLOUD_SECRET_KEY=您的SecretKey"
Environment="DOMAIN=您的域名"
Environment="SUBDOMAIN=子域名"
Environment="RECORD_LINE=默认"
Environment="TTL=600"
```

修改后重新加载服务配置：
```bash
sudo systemctl daemon-reload
sudo systemctl restart dnspod-ddns
```

### Windows 环境变量配置

#### 方法1：使用快速配置脚本（推荐）

```cmd
# 右键点击 setup_env.bat，选择"以管理员身份运行"
setup_env.bat
```

#### 方法2：通过系统属性设置

1. 右键点击"此电脑" → "属性"
2. 点击"高级系统设置"
3. 在"系统属性"窗口中点击"环境变量"
4. 在"系统变量"中点击"新建"，添加所需的环境变量

#### 方法3：通过命令行设置

```cmd
# 以管理员身份运行CMD
setx TENCENTCLOUD_SECRET_ID "你的SecretId" /M
setx TENCENTCLOUD_SECRET_KEY "你的SecretKey" /M
setx DOMAIN "你的域名.com" /M
setx SUBDOMAIN "align" /M
```


## 获取腾讯云 API 密钥

1. 登录 [腾讯云控制台](https://console.cloud.tencent.com/)
2. 进入 [访问密钥](https://console.cloud.tencent.com/cam/capi) 页面
3. 创建密钥并记录 SecretId 和 SecretKey

## 注意事项

- Linux 服务默认以 `nobody` 用户运行，具有严格的安全限制
- Windows 服务需要管理员权限安装
- 建议将环境变量配置在服务文件中，而不是系统环境变量
- 程序会每10分钟检查一次 IP 变化，如果 IP 未变化则不会更新 DNS 记录

## 故障排查

### Linux
```bash
# 查看服务状态
sudo systemctl status dnspod-ddns

# 查看详细日志
sudo journalctl -u dnspod-ddns -n 50

# 测试环境变量配置
export TENCENTCLOUD_SECRET_ID="your_id"
export TENCENTCLOUD_SECRET_KEY="your_key"
export DOMAIN="your_domain"
./dnspod-ddns
```

### Windows
```powershell
# 查看Windows事件日志
eventvwr.msc

# 测试环境变量配置
$env:TENCENTCLOUD_SECRET_ID="your_id"
$env:TENCENTCLOUD_SECRET_KEY="your_key"
$env:DOMAIN="your_domain"
.\ddns.exe
```

## 许可证

MIT License 