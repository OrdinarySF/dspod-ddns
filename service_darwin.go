//go:build darwin
// +build darwin

package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func runService(isDebug bool) {
	log.Println("DNSPod DDNS 服务已启动（macOS），将每10分钟更新一次DNS记录")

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
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("获取用户主目录失败:", err)
	}

	exePath, err := os.Executable()
	if err != nil {
		log.Fatal("获取可执行文件路径失败:", err)
	}

	plistPath := filepath.Join(homeDir, "Library/LaunchAgents/com.dnspod.ddns.plist")
	plistContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.dnspod.ddns</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
    </array>
    <key>EnvironmentVariables</key>
    <dict>
        <key>TENCENTCLOUD_SECRET_ID</key>
        <string>YOUR_SECRET_ID_HERE</string>
        <key>TENCENTCLOUD_SECRET_KEY</key>
        <string>YOUR_SECRET_KEY_HERE</string>
        <key>DOMAIN</key>
        <string>example.com</string>
        <key>SUBDOMAIN</key>
        <string>align</string>
        <key>RECORD_LINE</key>
        <string>默认</string>
        <key>TTL</key>
        <string>600</string>
    </dict>
    <key>StartInterval</key>
    <integer>600</integer>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <false/>
</dict>
</plist>
`, exePath)

	if err := os.MkdirAll(filepath.Dir(plistPath), 0755); err != nil {
		log.Fatal("创建目录失败:", err)
	}

	if err := os.WriteFile(plistPath, []byte(plistContent), 0644); err != nil {
		log.Fatal("创建plist文件失败:", err)
	}

	log.Printf("服务配置文件已创建: %s", plistPath)
	log.Println("请编辑该文件设置您的环境变量")
	log.Printf("使用以下命令加载服务: launchctl load %s", plistPath)
}

func removeService() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("获取用户主目录失败:", err)
	}

	plistPath := filepath.Join(homeDir, "Library/LaunchAgents/com.dnspod.ddns.plist")

	log.Printf("请使用以下命令卸载服务:")
	log.Printf("launchctl unload %s", plistPath)
	log.Printf("rm %s", plistPath)
}

func startService() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("获取用户主目录失败:", err)
	}

	plistPath := filepath.Join(homeDir, "Library/LaunchAgents/com.dnspod.ddns.plist")
	log.Printf("请使用以下命令启动服务: launchctl load %s", plistPath)
}

func stopService() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("获取用户主目录失败:", err)
	}

	plistPath := filepath.Join(homeDir, "Library/LaunchAgents/com.dnspod.ddns.plist")
	log.Printf("请使用以下命令停止服务: launchctl unload %s", plistPath)
}

func isWindowsService() (bool, error) {
	return false, nil
}
