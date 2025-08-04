//go:build linux
// +build linux

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func runService(isDebug bool) {
	log.Println("DNSPod DDNS 服务已启动（Linux），将每10分钟更新一次DNS记录")

	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go performDNSUpdate()

	for {
		select {
		case <-ticker.C:
			go performDNSUpdate()
		case sig := <-sigChan:
			log.Printf("收到信号 %v，正在关闭服务...", sig)
			return
		}
	}
}

func installService() {
	if os.Geteuid() != 0 {
		log.Fatal("安装服务需要root权限")
	}

	exePath, err := os.Executable()
	if err != nil {
		log.Fatal("获取可执行文件路径失败:", err)
	}

	targetPath := "/usr/local/bin/dnspod-ddns"

	serviceContent := fmt.Sprintf(`[Unit]
Description=DNSPod Dynamic DNS Service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s
Restart=always
RestartSec=30
User=nobody
Group=nogroup

# 环境变量配置文件
EnvironmentFile=-/etc/dnspod-ddns/config

# 安全设置
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true

[Install]
WantedBy=multi-user.target
`, targetPath)

	servicePath := "/etc/systemd/system/dnspod-ddns.service"
	err = os.WriteFile(servicePath, []byte(serviceContent), 0644)
	if err != nil {
		log.Fatal("创建服务文件失败:", err)
	}

	if err := exec.Command("cp", exePath, targetPath).Run(); err != nil {
		log.Fatal("复制可执行文件失败:", err)
	}

	if err := exec.Command("chmod", "+x", targetPath).Run(); err != nil {
		log.Fatal("设置执行权限失败:", err)
	}

	// 创建配置目录
	configDir := "/etc/dnspod-ddns"
	if err := os.MkdirAll(configDir, 0755); err != nil {
		log.Fatal("创建配置目录失败:", err)
	}

	// 创建配置文件模板
	configContent := `# DNSPod DDNS 配置文件
# 请填写您的实际值

TENCENTCLOUD_SECRET_ID=your_secret_id_here
TENCENTCLOUD_SECRET_KEY=your_secret_key_here
DOMAIN=example.com
SUBDOMAIN=align
RECORD_LINE=默认
TTL=600
`
	configPath := filepath.Join(configDir, "config")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
			log.Fatal("创建配置文件失败:", err)
		}
	}

	if err := exec.Command("systemctl", "daemon-reload").Run(); err != nil {
		log.Fatal("重新加载systemd配置失败:", err)
	}

	if err := exec.Command("systemctl", "enable", "dnspod-ddns.service").Run(); err != nil {
		log.Fatal("启用服务失败:", err)
	}

	log.Println("服务安装成功")
	log.Printf("请编辑 %s 设置您的环境变量", configPath)
	log.Println("然后运行: systemctl start dnspod-ddns")
}

func removeService() {
	if os.Geteuid() != 0 {
		log.Fatal("卸载服务需要root权限")
	}

	if err := exec.Command("systemctl", "stop", "dnspod-ddns.service").Run(); err != nil {
		log.Printf("停止服务失败: %v", err)
	}

	if err := exec.Command("systemctl", "disable", "dnspod-ddns.service").Run(); err != nil {
		log.Printf("禁用服务失败: %v", err)
	}

	servicePath := "/etc/systemd/system/dnspod-ddns.service"
	if err := os.Remove(servicePath); err != nil {
		log.Printf("删除服务文件失败: %v", err)
	}

	binaryPath := "/usr/local/bin/dnspod-ddns"
	if err := os.Remove(binaryPath); err != nil {
		log.Printf("删除可执行文件失败: %v", err)
	}

	if err := exec.Command("systemctl", "daemon-reload").Run(); err != nil {
		log.Printf("重新加载systemd配置失败: %v", err)
	}

	log.Println("服务卸载成功")
}

func startService() {
	if os.Geteuid() != 0 {
		log.Fatal("启动服务需要root权限")
	}

	if err := exec.Command("systemctl", "start", "dnspod-ddns.service").Run(); err != nil {
		log.Fatal("启动服务失败:", err)
	}

	log.Println("服务启动成功")
}

func stopService() {
	if os.Geteuid() != 0 {
		log.Fatal("停止服务需要root权限")
	}

	if err := exec.Command("systemctl", "stop", "dnspod-ddns.service").Run(); err != nil {
		log.Fatal("停止服务失败:", err)
	}

	log.Println("服务停止成功")
}

func isWindowsService() (bool, error) {
	// 在Linux上，检查是否由systemd启动
	// 如果INVOCATION_ID环境变量存在，说明是由systemd启动的
	if os.Getenv("INVOCATION_ID") != "" {
		return true, nil
	}
	return false, nil
}
