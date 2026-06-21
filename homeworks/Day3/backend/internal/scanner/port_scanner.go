package scanner

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"mini-asm/internal/model"
)

// PortScanner performs port scanning on IP addresses or hostnames
type PortScanner struct {
	timeout       time.Duration
	maxWorkers    int
	commonPorts   []int
	authorizedIPs map[string]bool
}

// NewPortScanner creates a new port scanner with safety restrictions
func NewPortScanner() *PortScanner {
	log.Println("⚠️⚠️⚠️ PORT SCANNING IS ACTIVE RECONNAISSANCE ⚠️⚠️⚠️")
	log.Println("⚠️ Port scanning without authorization may be ILLEGAL")
	log.Println("⚠️ Only scan systems you own or have written permission to scan")
	log.Println("⚠️ For this exercise: ONLY scan 127.0.0.1 (localhost)")

	return &PortScanner{
		timeout:    500 * time.Millisecond,
		maxWorkers: 50,
		commonPorts: []int{
			21, 22, 23, 25, 53, 80, 110, 143, 443, 445, 3306, 3389, 5432, 5900, 8080, 8443,
		},
		authorizedIPs: map[string]bool{
			"127.0.0.1": true,
			"localhost": true,
			"::1":       true,
		},
	}
}

// Type returns the scan type identifier
func (s *PortScanner) Type() model.ScanType {
	return model.ScanTypePort
}

// Scan performs port scanning on a target IP address or domain
func (s *PortScanner) Scan(asset *model.Asset) (*model.PortScanResult, error) {
	if asset.Type != model.TypeIP && asset.Type != model.TypeDomain {
		return nil, fmt.Errorf("port scan requires IP or domain asset, got: %s", asset.Type)
	}

	target := asset.Name

	// Safety check
	if !s.isAuthorized(target) {
		return nil, fmt.Errorf("⚠️ UNAUTHORIZED PORT SCAN BLOCKED: target %s is not a local host. Scanning public IPs is restricted.", target)
	}

	log.Printf("🔴 ACTIVE PORT SCAN INITIATED on %s", target)
	startTime := time.Now()

	portsChan := make(chan int, len(s.commonPorts))
	resultsChan := make(chan model.OpenPort, len(s.commonPorts))
	var wg sync.WaitGroup

	// Worker pool
	for i := 0; i < s.maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range portsChan {
				if s.scanPort(target, port) {
					service, version := s.detectService(target, port)
					resultsChan <- model.OpenPort{
						Port:     port,
						Protocol: "tcp",
						State:    "open",
						Service:  service,
						Version:  version,
					}
				}
			}
		}()
	}

	for _, port := range s.commonPorts {
		portsChan <- port
	}
	close(portsChan)

	wg.Wait()
	close(resultsChan)

	var openPorts []model.OpenPort
	for p := range resultsChan {
		openPorts = append(openPorts, p)
	}

	duration := time.Since(startTime).Milliseconds()
	closedPorts := len(s.commonPorts) - len(openPorts)

	return &model.PortScanResult{
		IPAddress:      target,
		OpenPorts:      openPorts,
		ClosedPorts:    closedPorts,
		TotalScanned:   len(s.commonPorts),
		ScanDurationMS: duration,
		CreatedAt:      time.Now(),
	}, nil
}

func (s *PortScanner) isAuthorized(target string) bool {
	if s.authorizedIPs[target] {
		return true
	}

	ips, err := net.LookupIP(target)
	if err != nil {
		return false
	}

	for _, ip := range ips {
		if s.authorizedIPs[ip.String()] {
			return true
		}
	}

	return false
}

func (s *PortScanner) scanPort(target string, port int) bool {
	address := net.JoinHostPort(target, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", address, s.timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func (s *PortScanner) detectService(target string, port int) (string, string) {
	address := net.JoinHostPort(target, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", address, s.timeout)
	if err != nil {
		return "unknown", ""
	}
	defer conn.Close()

	// Set reading timeout
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Some common protocols send banner first, others wait (like HTTP)
	// Try standard banner grab first
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err == nil && n > 0 {
		banner := string(buf[:n])
		if len(banner) >= 8 && banner[:8] == "SSH-2.0-" {
			return "ssh", banner[:n-1] // strip newline
		}
		if len(banner) >= 4 && banner[:4] == "220 " {
			return "ftp", banner
		}
	}

	// Fallbacks
	switch port {
	case 80, 8080:
		return "http", ""
	case 443, 8443:
		return "https", ""
	case 5432:
		return "postgresql", ""
	case 3306:
		return "mysql", ""
	}

	return "unknown", ""
}
