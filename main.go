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
//   Windows: go build -ldflags "-s -w" -o ddns.exe
//   Linux:   go build -ldflags "-s -w" -o dnspod-ddns
//
// 使用方法：
//   Windows:
//     .\ddns.exe install   - 安装服务
//     .\ddns.exe remove    - 卸载服务
//     .\ddns.exe start     - 启动服务
//     .\ddns.exe stop      - 停止服务
//     .\ddns.exe           - 直接运行（非服务模式）
//   Linux:
//     sudo ./dnspod-ddns install   - 安装服务
//     sudo ./dnspod-ddns remove    - 卸载服务
//     sudo ./dnspod-ddns start     - 启动服务
//     sudo ./dnspod-ddns stop      - 停止服务
//     ./dnspod-ddns                - 直接运行（非服务模式）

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
)

var (
	serviceName = "DNSPodDDNS"
	displayName = "DNSPod Dynamic DNS Service"
	serviceDesc = "定时更新DNSPod DNS记录到当前公网IP地址"
)

// Config 存储应用程序配置
type Config struct {
	SecretID   string
	SecretKey  string
	Domain     string
	SubDomain  string
	RecordLine string
	TTL        uint64
}

// loadConfig 从环境变量加载配置
func loadConfig() (*Config, error) {
	cfg := &Config{
		SecretID:   os.Getenv("TENCENTCLOUD_SECRET_ID"),
		SecretKey:  os.Getenv("TENCENTCLOUD_SECRET_KEY"),
		Domain:     os.Getenv("DOMAIN"),
		SubDomain:  getEnvWithDefault("SUBDOMAIN", "align"),
		RecordLine: getEnvWithDefault("RECORD_LINE", "默认"),
		TTL:        getEnvAsUint64("TTL", 600),
	}

	if cfg.SecretID == "" || cfg.SecretKey == "" || cfg.Domain == "" {
		return nil, fmt.Errorf("必要的环境变量未设置: TENCENTCLOUD_SECRET_ID, TENCENTCLOUD_SECRET_KEY, DOMAIN")
	}

	return cfg, nil
}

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
	isService, err := isWindowsService()
	if err != nil {
		log.Fatal("检查服务状态失败:", err)
	}

	if isService {
		runService(false)
	} else {
		// 非服务模式，执行一次DNS更新
		log.Println("以调试模式运行...")
		performDNSUpdate()
	}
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

	// 加载配置
	cfg, err := loadConfig()
	if err != nil {
		log.Printf("配置加载失败: %v", err)
		return
	}

	// 初始化DNSPod客户端
	client, err := createDNSPodClient(cfg.SecretID, cfg.SecretKey)
	if err != nil {
		log.Printf("创建 DNSPod 客户端失败: %v", err)
		return
	}

	// 更新DNS记录
	if err := upsertRecord(context.Background(), client, cfg.Domain, cfg.SubDomain, cfg.RecordLine, ip, cfg.TTL); err != nil {
		log.Printf("同步 DNS 记录失败: %v", err)
		return
	}

	log.Println("DNS 记录同步完成 ✅")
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
		url         string
		patterns    []string
		userAgent   string
		isPlainText bool
	}{
		{
			// u.sb 返回纯文本IP地址
			url:         "http://u.sb",
			patterns:    []string{},
			userAgent:   "curl/7.64.1",
			isPlainText: true,
		},
		{
			url:         "https://ipinfo.io/ip",
			patterns:    []string{},
			userAgent:   "curl/7.64.1",
			isPlainText: true,
		},
		{
			url: "https://tool.lu/ip/",
			patterns: []string{
				`你的外网IP地址是：\s*(\b(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(?:\.(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})\b`,
				`当前IP[：:]\s*([0-9]{1,3}(?:\.[0-9]{1,3}){3})`,
				`IP[：:]\s*([0-9]{1,3}(?:\.[0-9]{1,3}){3})`,
			},
			userAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			isPlainText: false,
		},
	}

	// 尝试所有来源，带重试机制
	var lastErr error
	maxRetries := 2

	for retry := 0; retry < maxRetries; retry++ {
		for _, source := range sources {
			ip, err := tryGetIP(client, source.url, source.patterns, source.userAgent, source.isPlainText)
			if err == nil {
				return ip, nil
			}
			lastErr = err
			log.Printf("从 %s 获取 IP 失败: %v", source.url, err)
		}

		if retry < maxRetries-1 {
			log.Printf("重试获取IP (尝试 %d/%d)...", retry+2, maxRetries)
			time.Sleep(2 * time.Second)
		}
	}

	return "", fmt.Errorf("所有 IP 获取来源均失败，最后错误: %v", lastErr)
}

// tryGetIP 尝试从指定 URL 获取 IP
func tryGetIP(client *http.Client, url string, patterns []string, userAgent string, isPlainText bool) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	// 使用指定的 User-Agent
	req.Header.Set("User-Agent", userAgent)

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

	// 如果是纯文本响应，直接尝试解析
	if isPlainText {
		bodyStr := strings.TrimSpace(string(body))
		// 移除可能的换行符
		bodyStr = strings.Split(bodyStr, "\n")[0]
		bodyStr = strings.Split(bodyStr, "\r")[0]
		if isValidIPv4(bodyStr) {
			return bodyStr, nil
		}
		return "", fmt.Errorf("纯文本响应中未找到有效的 IPv4 地址: %s", bodyStr)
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
