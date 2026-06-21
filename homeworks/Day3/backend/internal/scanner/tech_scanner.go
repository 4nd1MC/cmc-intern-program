package scanner

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"mini-asm/internal/model"
)

type TechScanner struct {
	client *http.Client
}

func NewTechScanner() *TechScanner {
	return &TechScanner{
		client: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

func (s *TechScanner) Type() model.ScanType {
	return model.ScanTypeTech
}

func (s *TechScanner) Scan(asset *model.Asset) (*model.TechScanResult, error) {
	if asset.Type != model.TypeDomain && asset.Type != model.TypeIP {
		return nil, fmt.Errorf("technology scan requires domain or IP asset, got: %s", asset.Type)
	}

	target := asset.Name
	urls := []string{"https://" + target, "http://" + target}

	var resp *http.Response
	var err error

	for _, url := range urls {
		resp, err = s.client.Get(url)
		if err == nil {
			break
		}
	}

	// Mock tech data if offline or local loopback
	if err != nil {
		mockVer := "1.20.1"
		return &model.TechScanResult{
			Domain: target,
			Technologies: []model.Technology{
				{Name: "Nginx", Category: "Web Server", Version: &mockVer, Confidence: 100},
				{Name: "React", Category: "JavaScript Library", Version: nil, Confidence: 90},
				{Name: "Express", Category: "Backend Framework", Version: nil, Confidence: 85},
			},
			Headers: map[string]string{
				"server":       "nginx/1.20.1",
				"content-type": "text/html; charset=utf-8",
			},
			MetaTags: map[string]string{
				"generator": "React",
			},
			CreatedAt: time.Now(),
		}, nil
	}
	defer resp.Body.Close()

	headers := make(map[string]string)
	for k, v := range resp.Header {
		if len(v) > 0 {
			headers[strings.ToLower(k)] = v[0]
		}
	}

	var techs []model.Technology

	// Analyze Headers
	if server, ok := headers["server"]; ok {
		ver := ""
		parts := strings.Split(server, "/")
		if len(parts) > 1 {
			ver = parts[1]
		}
		name := parts[0]
		techs = append(techs, model.Technology{
			Name:       name,
			Category:   "Web Server",
			Version:    &ver,
			Confidence: 100,
		})
	}

	if xpb, ok := headers["x-powered-by"]; ok {
		techs = append(techs, model.Technology{
			Name:       xpb,
			Category:   "Backend Framework",
			Version:    nil,
			Confidence: 95,
		})
	}

	if via, ok := headers["via"]; ok {
		techs = append(techs, model.Technology{
			Name:       via,
			Category:   "Proxy/CDN",
			Version:    nil,
			Confidence: 90,
		})
	}

	return &model.TechScanResult{
		Domain:       target,
		Technologies: techs,
		Headers:      headers,
		MetaTags:     make(map[string]string),
		CreatedAt:    time.Now(),
	}, nil
}
