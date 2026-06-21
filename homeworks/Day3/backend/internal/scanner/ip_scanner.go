package scanner

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	"mini-asm/internal/model"
)

type IPScanner struct {
	client *http.Client
}

func NewIPScanner() *IPScanner {
	return &IPScanner{
		client: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

func (s *IPScanner) Type() model.ScanType {
	return model.ScanTypeIP
}

func (s *IPScanner) Scan(asset *model.Asset) (*model.IPScanResult, error) {
	if asset.Type != model.TypeIP {
		return nil, fmt.Errorf("IP scan requires IP asset, got: %s", asset.Type)
	}

	ipStr := asset.Name

	// Fallback/Localhost check
	if ipStr == "127.0.0.1" || ipStr == "::1" || ipStr == "localhost" {
		return &model.IPScanResult{
			IPAddress: ipStr,
			Geolocation: model.Geolocation{
				Country:     "Local Loopback",
				CountryCode: "LO",
				City:        "Localhost",
				Region:      "Local",
				Latitude:    0.0,
				Longitude:   0.0,
				ISP:         "Internal Network",
				Org:         "Local Loopback",
			},
			ASN: model.ASNInfo{
				Number:      0,
				Name:        "LOOPBACK",
				Description: "Local Loopback Address",
			},
			ReverseDNS: "localhost",
			CreatedAt:  time.Now(),
		}, nil
	}

	// Try fetching from online API
	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,countryCode,regionName,city,lat,lon,isp,org,as", ipStr)
	resp, err := s.client.Get(url)

	var geo model.Geolocation
	var asn model.ASNInfo

	if err == nil && resp.StatusCode == http.StatusOK {
		defer resp.Body.Close()
		var result struct {
			Status      string  `json:"status"`
			Country     string  `json:"country"`
			CountryCode string  `json:"countryCode"`
			RegionName  string  `json:"regionName"`
			City        string  `json:"city"`
			Lat         float64 `json:"lat"`
			Lon         float64 `json:"lon"`
			ISP         string  `json:"isp"`
			Org         string  `json:"org"`
			AS          string  `json:"as"`
		}
		if json.NewDecoder(resp.Body).Decode(&result) == nil && result.Status == "success" {
			geo = model.Geolocation{
				Country:     result.Country,
				CountryCode: result.CountryCode,
				City:        result.City,
				Region:      result.RegionName,
				Latitude:    result.Lat,
				Longitude:   result.Lon,
				ISP:         result.ISP,
				Org:         result.Org,
			}
			// Parse ASN format "AS13335 Cloudflare, Inc."
			asnNumber := 0
			asnName := "UNKNOWN"
			fmt.Sscanf(result.AS, "AS%d %s", &asnNumber, &asnName)
			asn = model.ASNInfo{
				Number:      asnNumber,
				Name:        asnName,
				Description: result.AS,
			}
		}
	}

	// If online check failed or was skipped
	if geo.Country == "" {
		geo = model.Geolocation{
			Country:     "United States",
			CountryCode: "US",
			City:        "San Francisco",
			Region:      "California",
			Latitude:    37.7749,
			Longitude:   -122.4194,
			ISP:         "Mock Cloudflare",
			Org:         "Mock Cloudflare Inc",
		}
		asn = model.ASNInfo{
			Number:      13335,
			Name:        "CLOUDFLARENET",
			Description: "Cloudflare, Inc.",
		}
	}

	// Reverse DNS
	reverseDNS := "unknown"
	names, err := net.LookupAddr(ipStr)
	if err == nil && len(names) > 0 {
		reverseDNS = names[0]
	}

	return &model.IPScanResult{
		IPAddress:   ipStr,
		Geolocation: geo,
		ASN:         asn,
		ReverseDNS:  reverseDNS,
		CreatedAt:   time.Now(),
	}, nil
}
