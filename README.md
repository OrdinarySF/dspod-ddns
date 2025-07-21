# DNSPod 动态DNS Windows服务

这是一个自动更新DNSPod DNS记录的Windows服务程序，每10分钟检查一次公网IP地址并更新到指定域名的A记录。

## 功能特性

- 🔄 自动获取当前公网IP地址
- 🌐 使用腾讯云DNSPod API更新DNS记录
- 🕐 每10分钟自动执行一次更新
- 🛠️ 支持Windows服务模式运行
- 📝 详细的日志记录
- ⚡ 智能判断：仅在IP发生变化时更新记录

## 环境要求

- Windows 7/8/10/11 或 Windows Server
- Go 1.20+ （开发环境）
- 腾讯云账号及DNSPod API密钥

## 编译

```bash
# 获取依赖包
go mod tidy

# 编译为Windows可执行文件
go build -ldflags "-s -w" -o ddns.exe
```

## 配置环境变量

在Windows系统中设置以下环境变量：

### 必需的环境变量

- `TENCENTCLOUD_SECRET_ID`: 腾讯云账号SecretId
- `TENCENTCLOUD_SECRET_KEY`: 腾讯云账号SecretKey  
- `DOMAIN`: 需要更新的主域名，如 "example.com"

### 可选的环境变量

- `SUBDOMAIN`: 主机记录，默认为 "align"（可设置为 "@", "www" 等）
- `RECORD_LINE`: 记录线路，默认为 "默认"
- `TTL`: TTL秒数，默认为 600

### 设置环境变量的方法

#### 方法1：使用快速配置脚本（推荐）

项目提供了两个快速配置脚本，可以自动设置所有需要的环境变量：

**批处理脚本版本:**
```cmd
# 右键点击 setup_env.bat，选择"以管理员身份运行"
setup_env.bat
```

**PowerShell脚本版本:**
```powershell
# 以管理员身份运行PowerShell，然后执行：
.\setup_env.ps1

# 或者可以通过参数直接设置：
.\setup_env.ps1 -SecretId "你的SecretId" -SecretKey "你的SecretKey" -Domain "你的域名.com"
```

这些脚本会：
- 自动检查管理员权限
- 交互式引导用户输入配置信息
- 一次性设置所有环境变量
- 提供配置确认和错误处理

#### 方法2：通过系统属性设置

1. 右键点击"此电脑" → "属性"
2. 点击"高级系统设置"
3. 在"系统属性"窗口中点击"环境变量"
4. 在"系统变量"中点击"新建"，添加所需的环境变量

#### 方法3：通过命令行设置

```cmd
# 以管理员身份运行CMD，然后执行：
setx TENCENTCLOUD_SECRET_ID "你的SecretId" /M
setx TENCENTCLOUD_SECRET_KEY "你的SecretKey" /M
setx DOMAIN "你的域名.com" /M
setx SUBDOMAIN "align" /M
```

## 使用方法

### 调试模式（直接运行）

```cmd
# 直接运行程序，执行一次DNS更新
ddns.exe

# 或者使用调试模式运行服务
ddns.exe debug
```

### Windows服务模式

#### 1. 安装服务

```cmd
# 以管理员身份运行CMD
ddns.exe install
```

#### 2. 启动服务

```cmd
ddns.exe start
```

#### 3. 停止服务

```cmd
ddns.exe stop
```

#### 4. 卸载服务

```cmd
ddns.exe remove
```

### 通过Windows服务管理器操作

1. 按 `Win + R`，输入 `services.msc` 打开服务管理器
2. 找到 "DNSPod Dynamic DNS Service" 服务
3. 右键可以启动、停止、重启服务
4. 双击可以查看服务详细信息和设置启动类型

## 日志查看

### 服务模式日志

服务运行时的日志会记录在Windows事件查看器中：

1. 按 `Win + R`，输入 `eventvwr.msc` 打开事件查看器
2. 展开 "Windows日志" → "应用程序"
3. 查找来源为程序名称的日志条目

### 调试模式日志

在调试模式下，日志会直接输出到控制台。

## 服务自动启动设置

安装服务后，如需开机自动启动：

1. 打开服务管理器 (`services.msc`)
2. 找到 "DNSPod Dynamic DNS Service"
3. 右键 → "属性"
4. 将"启动类型"设置为"自动"

## 获取腾讯云API密钥

1. 登录 [腾讯云控制台](https://console.cloud.tencent.com/)
2. 访问 [API密钥管理](https://console.cloud.tencent.com/cam/capi)
3. 创建密钥或查看现有密钥
4. 记录 SecretId 和 SecretKey

## 故障排除

### 常见错误

1. **"获取外网 IP 失败"**
   - 检查网络连接
   - 可能是IP查询服务暂时不可用，程序会在下次定时执行时重试

2. **"请设置必要的环境变量"**
   - 确保已正确设置 `TENCENTCLOUD_SECRET_ID`、`TENCENTCLOUD_SECRET_KEY`、`DOMAIN` 环境变量
   - 重启服务或重新运行程序

3. **"API返回错误"**
   - 检查API密钥是否正确
   - 确认域名是否已添加到DNSPod中
   - 检查API调用频率是否过高

4. **服务无法启动**
   - 以管理员身份运行
   - 检查可执行文件路径是否正确
   - 查看事件查看器中的错误信息

### 测试连接

```cmd
# 先运行调试模式测试配置是否正确
ddns.exe debug
```

## 更新频率

程序默认每10分钟检查一次IP地址并更新DNS记录。只有当检测到IP地址发生变化时才会实际更新DNS记录，避免不必要的API调用。

## 注意事项

- 请妥善保管腾讯云API密钥，避免泄露
- 建议使用子账号API密钥，并仅授予DNSPod相关权限
- 程序会智能判断IP是否变化，仅在必要时更新记录
- 如果长时间未运行，建议先使用调试模式测试一次

## 版本信息

- 支持Go 1.20+
- 兼容Windows 7及以上版本
- 使用腾讯云DNSPod Go SDK

## 开源协议

本项目基于MIT协议开源。 