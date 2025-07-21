// dnspod_ddns.go
// 功能：
//   1. 抓取公网 IP 地址服务，提取当前外网 IPv4 地址。
//   2. 使用腾讯云 DNSPod Go SDK，将指定域名的 A 记录更新为该 IP。
//      - 若记录不存在则创建；
//      - 若已存在但值不同则修改；
//      - 若值相同则跳过。
// 依赖：Go 1.18+、go modules。
// 环境变量：
//   TENCENTCLOUD_SECRET_ID   —— 腾讯云账号 SecretId
//   TENCENTCLOUD_SECRET_KEY  —— 腾讯云账号 SecretKey
//   DOMAIN                   —— 需更新的主域名，如 "example.com"
//   SUBDOMAIN                —— 主机记录，如 "@"/"www"，缺省 "@"
//   RECORD_LINE              —— 记录线路，缺省 "默认"
//   TTL                      —— TTL 秒数，缺省 600
// 编译：
//   go mod init dnspod-ddns
//   go get github.com/tencentcloud/tencentcloud-sdk-go
//   go get golang.org/x/sys
//   go build -ldflags "-s -w" -o ddns.exe
//
// 使用方法：
//   .\ddns.exe install   - 安装服务
//   .\ddns.exe remove    - 卸载服务
//   .\ddns.exe start     - 启动服务
//   .\ddns.exe stop      - 停止服务
//   .\ddns.exe           - 直接运行（非服务模式）

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	dnspod "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dnspod/v20210323"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/debug"
	"golang.org/x/sys/windows/svc/mgr"
)

var (
	serviceName = "DNSPodDDNS"
	displayName = "DNSPod Dynamic DNS Service"
	serviceDesc = "定时更新DNSPod DNS记录到当前公网IP地址"
)

// ddnsService Windows服务结构体
type ddnsService struct{}

type aaService struct{}

func main() {
	// 配置日志格式
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// 检查命令行参数
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			installService()
			return
		case "remove":
			removeService()
			return
		case "start":
			startService()
			return
		case "stop":
			stopService()
			return
		case "debug":
			runService(true)
			return
		}
	}

	// 检查是否在服务环境中运行
	isWindowsService, err := svc.IsWindowsService()
	if err != nil {
		log.Fatal("检查服务状态失败:", err)
	}

	if isWindowsService {
		runService(false)
	} else {
		// 非服务模式，执行一次DNS更新
		log.Println("以调试模式运行...")
		performDNSUpdate()
	}
}

// runService 运行服务
func runService(isDebug bool) {
	var err error
	if isDebug {
		err = debug.Run(serviceName, &ddnsService{})
	} else {
		err = svc.Run(serviceName, &ddnsService{})
	}
	if err != nil {
		log.Fatalf("服务运行失败: %v", err)
	}
}

// Execute 实现服务接口，定时执行DNS更新
func (s *ddnsService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (ssec bool, errno uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPauseAndContinue
	changes <- svc.Status{State: svc.StartPending}

	// 创建定时器，每10分钟执行一次
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
	log.Println("DNSPod DDNS 服务已启动，将每10分钟更新一次DNS记录")

	// 立即执行一次
	go performDNSUpdate()

loop:
	for {
		select {
		case <-ticker.C:
			// 定时执行DNS更新
			go performDNSUpdate()
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				log.Println("收到停止信号，正在关闭服务...")
				break loop
			case svc.Pause:
				changes <- svc.Status{State: svc.Paused, Accepts: cmdsAccepted}
				log.Println("服务已暂停")
			case svc.Continue:
				changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
				log.Println("服务已恢复")
			default:
				log.Printf("接收到未知的服务控制请求: %d", c.Cmd)
			}
		}
	}

	changes <- svc.Status{State: svc.StopPending}
	log.Println("DNSPod DDNS 服务已停止")
	return
}

// performDNSUpdate 执行DNS更新逻辑
func performDNSUpdate() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("DNS更新过程中出现异常: %v", r)
		}
	}()

	log.Println("开始执行DNS更新...")

	// 获取当前公网IP
	ip, err := fetchPublicIP()
	if err != nil {
		log.Printf("获取外网 IP 失败: %v", err)
		return
	}
	log.Printf("当前外网 IP: %s", ip)

	// 读取环境变量配置
	secretID := os.Getenv("TENCENTCLOUD_SECRET_ID")
	secretKey := os.Getenv("TENCENTCLOUD_SECRET_KEY")
	domain := os.Getenv("DOMAIN")

	// 验证必要的环境变量
	if secretID == "" || secretKey == "" || domain == "" {
		log.Println("错误: 请设置必要的环境变量: TENCENTCLOUD_SECRET_ID, TENCENTCLOUD_SECRET_KEY, DOMAIN")
		return
	}

	// 设置可选环境变量的默认值
	subDomain := getEnvWithDefault("SUBDOMAIN", "align")
	recordLine := getEnvWithDefault("RECORD_LINE", "默认")
	ttl := getEnvAsUint64("TTL", 600)

	// 初始化DNSPod客户端
	client, err := createDNSPodClient(secretID, secretKey)
	if err != nil {
		log.Printf("创建 DNSPod 客户端失败: %v", err)
		return
	}

	// 更新DNS记录
	if err := upsertRecord(context.Background(), client, domain, subDomain, recordLine, ip, ttl); err != nil {
		log.Printf("同步 DNS 记录失败: %v", err)
		return
	}

	log.Println("DNS 记录同步完成 ✅")
}

// installService 安装Windows服务
func installService() {
	m, err := mgr.Connect()
	if err != nil {
		log.Fatal("连接到服务管理器失败:", err)
	}
	defer m.Disconnect()

	exepath, err := os.Executable()
	if err != nil {
		log.Fatal("获取可执行文件路径失败:", err)
	}

	s, err := m.OpenService(serviceName)
	if err == nil {
		s.Close()
		log.Fatal("服务已存在")
	}

	s, err = m.CreateService(serviceName, exepath, mgr.Config{
		DisplayName: displayName,
		Description: serviceDesc,
	})
	if err != nil {
		log.Fatal("创建服务失败:", err)
	}
	defer s.Close()

	log.Printf("服务 %s 安装成功", serviceName)
}

// removeService 卸载Windows服务
func removeService() {
	m, err := mgr.Connect()
	if err != nil {
		log.Fatal("连接到服务管理器失败:", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		log.Fatal("打开服务失败:", err)
	}
	defer s.Close()

	err = s.Delete()
	if err != nil {
		log.Fatal("删除服务失败:", err)
	}

	log.Printf("服务 %s 卸载成功", serviceName)
}

// startService 启动Windows服务
func startService() {
	m, err := mgr.Connect()
	if err != nil {
		log.Fatal("连接到服务管理器失败:", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		log.Fatal("打开服务失败:", err)
	}
	defer s.Close()

	err = s.Start()
	if err != nil {
		log.Fatal("启动服务失败:", err)
	}

	log.Printf("服务 %s 启动成功", serviceName)
}

// stopService 停止Windows服务
func stopService() {
	m, err := mgr.Connect()
	if err != nil {
		log.Fatal("连接到服务管理器失败:", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		log.Fatal("打开服务失败:", err)
	}
	defer s.Close()

	status, err := s.Control(svc.Stop)
	if err != nil {
		log.Fatal("停止服务失败:", err)
	}

	timeout := time.Now().Add(10 * time.Second)
	for status.State != svc.Stopped {
		if timeout.Before(time.Now()) {
			log.Fatal("服务停止超时")
		}
		time.Sleep(300 * time.Millisecond)
		status, err = s.Query()
		if err != nil {
			log.Fatal("查询服务状态失败:", err)
		}
	}

	log.Printf("服务 %s 停止成功", serviceName)
}

// getEnvWithDefault 获取环境变量，如果不存在则返回默认值
func getEnvWithDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsUint64 获取环境变量并转换为uint64，如果转换失败则返回默认值
func getEnvAsUint64(key string, defaultValue uint64) uint64 {
	strValue := os.Getenv(key)
	if strValue == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(strValue)
	if err != nil {
		log.Printf("环境变量 %s 的值 '%s' 不是有效的整数，使用默认值 %d", key, strValue, defaultValue)
		return defaultValue
	}

	return uint64(intValue)
}

// createDNSPodClient 创建DNSPod API客户端
func createDNSPodClient(secretID, secretKey string) (*dnspod.Client, error) {
	// 实例化一个认证对象，入参需要传入腾讯云账户secretId，secretKey
	credential := common.NewCredential(secretID, secretKey)

	// 实例化一个客户端配置对象
	cpf := profile.NewClientProfile()

	// DNSPod服务不需要指定地域
	return dnspod.NewClient(credential, "", cpf)
}

// fetchPublicIP 抓取网页并解析外网 IPv4
func fetchPublicIP() (string, error) {
	// 创建带超时的 HTTP 客户端
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// 定义多个 IP 查询服务及其对应的解析方法
	sources := []struct {
		url      string
		patterns []string
	}{
		{
			url: "https://tool.lu/ip/",
			patterns: []string{
				`你的外网IP地址是：\s*(\b(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(?:\.(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})\b`,
				`当前IP[：:]\s*([0-9]{1,3}(?:\.[0-9]{1,3}){3})`,
				`IP[：:]\s*([0-9]{1,3}(?:\.[0-9]{1,3}){3})`,
			},
		},
	}

	// 尝试所有来源
	var lastErr error
	for _, source := range sources {
		ip, err := tryGetIP(client, source.url, source.patterns)
		if err == nil {
			return ip, nil
		}
		lastErr = err
		log.Printf("从 %s 获取 IP 失败: %v, 尝试下一个来源", source.url, err)
	}

	return "", fmt.Errorf("所有 IP 获取来源均失败，最后错误: %v", lastErr)
}

// tryGetIP 尝试从指定 URL 获取 IP
func tryGetIP(client *http.Client, url string, patterns []string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	// 添加浏览器 User-Agent
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode == 204 {
		return "", fmt.Errorf("服务器返回 204 No Content，可能是反爬虫机制")
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP 状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// 尝试所有正则表达式
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindSubmatch(body)
		if len(matches) >= 2 {
			ip := string(matches[1])
			if isValidIPv4(ip) {
				return ip, nil
			}
		}
	}

	// 如果没有匹配的正则表达式，尝试直接解析响应体
	bodyStr := string(body)
	bodyStr = strings.TrimSpace(bodyStr)
	if isValidIPv4(bodyStr) {
		return bodyStr, nil
	}

	return "", fmt.Errorf("未找到有效的 IP 地址")
}

// isValidIPv4 验证 IPv4 地址格式
func isValidIPv4(ip string) bool {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}

	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil || num < 0 || num > 255 {
			return false
		}
	}

	return true
}

// upsertRecord 创建或更新 A 记录
func upsertRecord(ctx context.Context, client *dnspod.Client, domain, sub, line, ip string, ttl uint64) error {
	// 查询现有记录
	listReq := dnspod.NewDescribeRecordListRequest()
	listReq.Domain = common.StringPtr(domain)
	listReq.RecordType = common.StringPtr("A")
	listReq.RecordLine = common.StringPtr(line)

	listResp, err := client.DescribeRecordListWithContext(ctx, listReq)
	if err != nil {
		return handleSDKError("DescribeRecordList", err)
	}

	var rec *dnspod.RecordListItem
	for _, r := range listResp.Response.RecordList {
		if *r.Type == "A" && *r.Name == sub {
			rec = r
			break
		}
	}

	// 如果记录已存在且值相同，直接返回
	if rec != nil && *rec.Value == ip {
		log.Println("记录值未变化，跳过更新")
		return nil
	}

	if rec == nil {
		// 创建记录
		createReq := dnspod.NewCreateRecordRequest()
		createReq.Domain = common.StringPtr(domain)
		createReq.SubDomain = common.StringPtr(sub)
		createReq.RecordType = common.StringPtr("A")
		createReq.RecordLine = common.StringPtr(line)
		createReq.Value = common.StringPtr(ip)
		createReq.TTL = common.Uint64Ptr(ttl)

		_, err = client.CreateRecordWithContext(ctx, createReq)
		if err != nil {
			return handleSDKError("CreateRecord", err)
		}
		log.Printf("成功创建记录: %s.%s -> %s", sub, domain, ip)
		return nil
	}

	// 修改记录
	modifyReq := dnspod.NewModifyRecordRequest()
	modifyReq.Domain = common.StringPtr(domain)
	modifyReq.RecordId = rec.RecordId
	modifyReq.SubDomain = common.StringPtr(sub)
	modifyReq.RecordType = common.StringPtr("A")
	modifyReq.RecordLine = common.StringPtr(line)
	modifyReq.Value = common.StringPtr(ip)
	modifyReq.TTL = common.Uint64Ptr(ttl)

	_, err = client.ModifyRecordWithContext(ctx, modifyReq)
	if err != nil {
		return handleSDKError("ModifyRecord", err)
	}

	log.Printf("成功更新记录: %s.%s -> %s", sub, domain, ip)
	return nil
}

// handleSDKError 处理SDK错误，提供更友好的错误信息
func handleSDKError(action string, err error) error {
	if err == nil {
		return nil
	}

	// 检查是否为腾讯云SDK特定错误
	sdkErr, ok := err.(*errors.TencentCloudSDKError)
	if ok {
		return fmt.Errorf("API %s 返回错误: [%s] %s", action, sdkErr.Code, sdkErr.Message)
	}

	return fmt.Errorf("API %s 调用失败: %v", action, err)
}
