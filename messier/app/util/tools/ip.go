package tools

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// NetConfig 网络配置结构体
type NetConfig struct {
	Method  string // STATIC 或 DHCP
	IPAddr  string // IP地址
	Netmask string // 子网掩码
	Gateway string // 网关地址
}

// parseNetConf 解析 /etc/net.conf 文件
func parseNetConf() (*NetConfig, error) {
	file, err := os.Open("/etc/net.conf")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	config := &NetConfig{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 解析配置项
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "METHOD":
			config.Method = value
		case "IPADDR":
			config.IPAddr = value
		case "NETMASK":
			config.Netmask = value
		case "GATEWAY":
			config.Gateway = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return config, nil
}

// GetGatewayIP 获取网关IP地址，支持Linux和Windows系统
func GetGatewayIP() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return getWindowsGatewayIP()
	case "linux":
		return getLinuxGatewayIP()
	default:
		// 对于其他系统，尝试使用Linux方法
		return getLinuxGatewayIP()
	}
}

// GetIPAddress 获取IP地址，优先从 /etc/net.conf 文件读取
func GetIPAddress() (string, error) {
	if runtime.GOOS == "linux" {
		config, err := parseNetConf()
		if err == nil && config.IPAddr != "" {
			// 验证IP地址格式
			if net.ParseIP(config.IPAddr) != nil {
				return config.IPAddr, nil
			}
		}
	}

	// 如果配置文件读取失败，使用系统方法获取IP
	return getSystemIPAddress()
}

// GetNetmask 获取子网掩码，优先从 /etc/net.conf 文件读取
func GetNetmask() (string, error) {
	if runtime.GOOS == "linux" {
		config, err := parseNetConf()
		if err == nil && config.Netmask != "" {
			return config.Netmask, nil
		}
	}

	// 如果配置文件读取失败，使用系统方法获取子网掩码
	return getSystemNetmask()
}

// GetNetConfig 获取完整的网络配置信息
func GetNetConfig() (*NetConfig, error) {
	if runtime.GOOS == "linux" {
		return parseNetConf()
	}

	return nil, errors.New("仅支持Linux系统")
}

// getSystemIPAddress 使用系统方法获取IP地址
func getSystemIPAddress() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// getSystemNetmask 使用系统方法获取子网掩码
func getSystemNetmask() (string, error) {
	// 这里可以根据需要实现获取子网掩码的逻辑
	// 由于不同系统的实现方式不同，这里返回一个默认值
	return "255.255.255.0", nil
}

// getWindowsGatewayIP 获取Windows系统的网关IP
func getWindowsGatewayIP() (string, error) {
	// 使用ipconfig命令获取路由信息
	cmd := exec.Command("cmd", "/c", "ipconfig")
	output, err := cmd.Output()
	if err != nil {
		return "", err // 默认值
	}

	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// 查找默认网关
		if strings.Contains(line, "默认网关") || strings.Contains(line, "Default Gateway") {
			parts := strings.Split(line, ":")
			if len(parts) > 1 {
				gateway := strings.TrimSpace(parts[1])
				if gateway != "" && gateway != "::" {
					// 验证是否为有效的IP地址
					if net.ParseIP(gateway) != nil {
						return gateway, nil
					}
				}
			}
		}
	}

	// 如果上述方法失败，尝试使用route命令
	return getWindowsGatewayByRoute()
}

// getWindowsGatewayByRoute 使用route命令获取Windows网关IP
func getWindowsGatewayByRoute() (string, error) {
	cmd := exec.Command("cmd", "/c", "route print 0.0.0.0")
	output, err := cmd.Output()
	if err != nil {
		return "", err // 默认值
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)

		// 查找默认路由 (0.0.0.0)
		if len(fields) >= 3 && fields[0] == "0.0.0.0" && fields[1] == "0.0.0.0" {
			gateway := fields[2]
			if net.ParseIP(gateway) != nil {
				return gateway, nil
			}
		}
	}

	return "", err // 默认值
}

// getLinuxGatewayIP 获取Linux系统的网关IP
func getLinuxGatewayIP() (string, error) {
	// 优先从 /etc/net.conf 文件读取配置
	config, err := parseNetConf()
	if err == nil && config.Gateway != "" {
		// 验证网关IP地址格式
		if net.ParseIP(config.Gateway) != nil {
			return config.Gateway, nil
		}
	}

	// 如果配置文件读取失败或网关为空，使用原有方法作为备选
	// 方法1: 读取/proc/net/route文件
	gateway, err := getLinuxGatewayFromProc()
	if err == nil {
		return gateway, nil
	}

	// 方法2: 使用ip命令
	gateway, err = getLinuxGatewayByIP()
	if err == nil {
		return gateway, nil
	}

	// 方法3: 使用route命令
	gateway, err = getLinuxGatewayByRoute()
	if err == nil {
		return gateway, nil
	}

	return "", errors.New("获取网关IP失败") // 默认值
}

// getLinuxGatewayFromProc 从/proc/net/route文件读取网关IP
func getLinuxGatewayFromProc() (string, error) {
	file, err := os.Open("/proc/net/route")
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan() // 跳过标题行

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) >= 3 && fields[1] == "00000000" { // 默认路由
			gatewayHex := fields[2]
			// 将十六进制转换为IP地址
			gateway := hexToIP(gatewayHex)
			if gateway != "" {
				return gateway, nil
			}
		}
	}

	return "", errors.New("获取网关IP失败")
}

// getLinuxGatewayByIP 使用ip命令获取网关IP
func getLinuxGatewayByIP() (string, error) {
	cmd := exec.Command("ip", "route", "show", "default")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "default via ") {
			parts := strings.Split(line, " ")
			if len(parts) >= 3 {
				gateway := parts[2]
				if net.ParseIP(gateway) != nil {
					return gateway, nil
				}
			}
		}
	}

	return "", errors.New("获取网关IP失败")
}

// getLinuxGatewayByRoute 使用route命令获取网关IP
func getLinuxGatewayByRoute() (string, error) {
	cmd := exec.Command("route", "-n")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)

		if len(fields) >= 2 && fields[0] == "0.0.0.0" {
			gateway := fields[1]
			if net.ParseIP(gateway) != nil {
				return gateway, nil
			}
		}
	}

	return "", errors.New("获取网关IP失败")
}

// hexToIP 将十六进制字符串转换为IP地址
func hexToIP(hex string) string {
	if len(hex) != 8 {
		return ""
	}

	// 将十六进制字符串转换为字节
	var bytes [4]byte
	for i := 0; i < 4; i++ {
		var b byte
		fmt.Sscanf(hex[i*2:i*2+2], "%02x", &b)
		bytes[i] = b
	}

	// 创建IP地址
	ip := net.IPv4(bytes[0], bytes[1], bytes[2], bytes[3])
	return ip.String()
}
