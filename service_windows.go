//go:build windows
// +build windows

package main

import (
	"log"
	"os"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/debug"
	"golang.org/x/sys/windows/svc/mgr"
)

type ddnsService struct{}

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

func (s *ddnsService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (ssec bool, errno uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPauseAndContinue
	changes <- svc.Status{State: svc.StartPending}

	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
	log.Println("DNSPod DDNS 服务已启动，将每10分钟更新一次DNS记录")

	go performDNSUpdate()

loop:
	for {
		select {
		case <-ticker.C:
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

func isWindowsService() (bool, error) {
	return svc.IsWindowsService()
}
