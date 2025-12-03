package main

import (
	"flag"
	"log"

	"github.com/kardianos/service"
)

func main() {
	var configPath string
	var svcCmd string

	flag.StringVar(&configPath, "config", "config.yaml", "path to config file")
	flag.StringVar(&svcCmd, "service", "", "service command: install | uninstall | start | stop | restart")
	flag.Parse()

	svcConfig := &service.Config{
		Name:        "MonitorForward",
		DisplayName: "Monitor Forward Service",
		Description: "MySQL SQL monitor and Feishu alarm service",
	}

	// 确保服务启动时也会携带配置文件路径参数
	if configPath != "" {
		svcConfig.Arguments = []string{"-config", configPath}
	}

	prg := newProgram(configPath)

	s, err := service.New(prg, svcConfig)
	if err != nil {
		log.Fatalf("create service failed: %v", err)
	}

	// 安装/卸载/控制服务
	if svcCmd != "" {
		if err := service.Control(s, svcCmd); err != nil {
			log.Fatalf("service control (%s) failed: %v (valid: install, uninstall, start, stop, restart)", svcCmd, err)
		}
		log.Printf("service command '%s' executed successfully\n", svcCmd)
		return
	}

	// 直接运行：在命令行下为前台程序，在服务环境下为服务
	if err := s.Run(); err != nil {
		log.Fatalf("service run failed: %v", err)
	}
}

