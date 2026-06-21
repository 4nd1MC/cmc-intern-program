package model

import (
	"encoding/json"
	"time"
)

// ScanCategory represents the reconnaissance category of a scan
type ScanCategory string

const (
	ScanCategoryPassive ScanCategory = "passive"
	ScanCategoryActive  ScanCategory = "active"
)

// ScanType represents the type of scan being performed
type ScanType string

const (
	ScanTypeAll       ScanType = "all"
	ScanTypeSubdomain ScanType = "subdomain"
	ScanTypeDNS       ScanType = "dns"
	ScanTypeWHOIS     ScanType = "whois"
	ScanTypeCertTrans ScanType = "cert_trans"
	ScanTypeASN       ScanType = "asn"
	ScanTypeIP        ScanType = "ip"
	ScanTypePort      ScanType = "port"
	ScanTypeSSL       ScanType = "ssl"
	ScanTypeTech      ScanType = "tech"
)

// ScanStatus represents the status of a scan
type ScanStatus string

const (
	ScanStatusPending   ScanStatus = "pending"
	ScanStatusRunning   ScanStatus = "running"
	ScanStatusCompleted ScanStatus = "completed"
	ScanStatusFailed    ScanStatus = "failed"
	ScanStatusPartial   ScanStatus = "partial"
)

// ScanJob represents a scan task
type ScanJob struct {
	ID        string     `json:"id"`         // UUID
	AssetID   string     `json:"asset_id"`   // Foreign key to assets table
	ScanType  ScanType   `json:"scan_type"`  // Type of scan
	Status    ScanStatus `json:"status"`     // Current status
	StartedAt time.Time  `json:"started_at"` // When scan started
	EndedAt   *time.Time `json:"ended_at"`   // When scan completed (nullable)
	Error     string     `json:"error"`      // Error message if failed
	Results   int        `json:"results"`    // Number of results found
	CreatedAt time.Time  `json:"created_at"`
}

// Subdomain represents a discovered subdomain
type Subdomain struct {
	ID        string    `json:"id"`          // UUID
	AssetID   string    `json:"asset_id"`    // Parent domain asset
	ScanJobID string    `json:"scan_job_id"` // Which scan discovered this
	Name      string    `json:"name"`        // e.g., "api.example.com"
	Source    string    `json:"source"`      // How it was discovered
	IsActive  bool      `json:"is_active"`   // Reachable or not
	CreatedAt time.Time `json:"created_at"`
}

// DNSRecord represents a DNS record
type DNSRecord struct {
	ID         string    `json:"id"`          // UUID
	AssetID    string    `json:"asset_id"`    // Domain or subdomain asset
	ScanJobID  string    `json:"scan_job_id"` // Which scan discovered this
	RecordType string    `json:"record_type"` // A, AAAA, CNAME, MX, NS, TXT, SOA
	Name       string    `json:"name"`        // Record name
	Value      string    `json:"value"`       // Record value
	TTL        int       `json:"ttl"`         // Time to live
	CreatedAt  time.Time `json:"created_at"`
}

// WHOISRecord represents WHOIS information
type WHOISRecord struct {
	ID          string     `json:"id"`           // UUID
	AssetID     string     `json:"asset_id"`     // Domain asset
	ScanJobID   string     `json:"scan_job_id"`  // Which scan discovered this
	Registrar   string     `json:"registrar"`    // Domain registrar
	CreatedDate *time.Time `json:"created_date"` // Domain creation date (nullable)
	ExpiryDate  *time.Time `json:"expiry_date"`  // Domain expiry date (nullable)
	NameServers string     `json:"name_servers"` // JSON array of nameservers
	Status      string     `json:"status"`       // Domain status
	Emails      string     `json:"emails"`       // JSON array of contact emails
	RawData     string     `json:"raw_data"`     // Full WHOIS response
	CreatedAt   time.Time  `json:"created_at"`
}

// GenericScanResult stores other scan types details as JSONB
type GenericScanResult struct {
	ID        string          `json:"id"`
	AssetID   string          `json:"asset_id"`
	ScanJobID string          `json:"scan_job_id"`
	ScanType  ScanType        `json:"scan_type"`
	Data      json.RawMessage `json:"data"`
	CreatedAt time.Time       `json:"created_at"`
}

// IPScanResult stores IP scan details
type IPScanResult struct {
	IPAddress   string      `json:"ip_address"`
	Geolocation Geolocation `json:"geolocation"`
	ASN         ASNInfo     `json:"asn"`
	ReverseDNS  string      `json:"reverse_dns"`
	CreatedAt   time.Time   `json:"created_at"`
}

// Geolocation details
type Geolocation struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	ISP         string  `json:"isp"`
	Org         string  `json:"org"`
}

// ASNInfo details
type ASNInfo struct {
	Number      int    `json:"number"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// PortScanResult stores open ports details
type PortScanResult struct {
	IPAddress      string     `json:"ip_address"`
	OpenPorts      []OpenPort `json:"open_ports"`
	ClosedPorts    int        `json:"closed_ports"`
	TotalScanned   int        `json:"total_scanned"`
	ScanDurationMS int64      `json:"scan_duration_ms"`
	CreatedAt      time.Time  `json:"created_at"`
}

// OpenPort detail
type OpenPort struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	State    string `json:"state"`
	Service  string `json:"service"`
	Version  string `json:"version"`
}

// SSLScanResult stores TLS scan details
type SSLScanResult struct {
	Domain      string             `json:"domain"`
	Certificate CertificateDetails `json:"certificate"`
	Connection  TLSConnectionInfo  `json:"connection"`
	Grade       string             `json:"grade"`
	Issues      []string           `json:"issues"`
	CreatedAt   time.Time          `json:"created_at"`
}

// CertificateDetails detail
type CertificateDetails struct {
	SubjectSubject  string    `json:"subject"`
	Issuer          string    `json:"issuer"`
	SerialNumber    string    `json:"serial_number"`
	ValidFrom       time.Time `json:"valid_from"`
	ValidUntil      time.Time `json:"valid_until"`
	DaysUntilExpiry int       `json:"days_until_expiry"`
	IsExpired       bool      `json:"is_expired"`
	IsSelfSigned    bool      `json:"is_self_signed"`
	SAN             []string  `json:"san"`
}

// TLSConnectionInfo detail
type TLSConnectionInfo struct {
	TLSVersion  string `json:"tls_version"`
	CipherSuite string `json:"cipher_suite"`
	KeyExchange string `json:"key_exchange"`
}

// TechScanResult stores detected technologies
type TechScanResult struct {
	Domain       string            `json:"domain"`
	Technologies []Technology      `json:"technologies"`
	Headers      map[string]string `json:"headers"`
	MetaTags     map[string]string `json:"meta_tags"`
	CreatedAt    time.Time         `json:"created_at"`
}

// Technology detail
type Technology struct {
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Version    *string `json:"version"`
	Confidence int     `json:"confidence"`
}

// IsValidScanType checks if the given scan type is valid
func IsValidScanType(t ScanType) bool {
	switch t {
	case ScanTypeAll,
		ScanTypeSubdomain,
		ScanTypeDNS,
		ScanTypeWHOIS,
		ScanTypeCertTrans,
		ScanTypeASN,
		ScanTypeIP,
		ScanTypePort,
		ScanTypeSSL,
		ScanTypeTech:
		return true
	}
	return false
}

// Category returns the reconnaissance category for this scan type
func (st ScanType) Category() ScanCategory {
	switch st {
	case ScanTypeAll, ScanTypeDNS, ScanTypeWHOIS, ScanTypeSubdomain, ScanTypeCertTrans, ScanTypeASN, ScanTypeIP:
		return ScanCategoryPassive
	case ScanTypePort, ScanTypeSSL, ScanTypeTech:
		return ScanCategoryActive
	default:
		return ScanCategoryPassive
	}
}

// RequiresPermission returns true if this scan type requires authorization
func (st ScanType) RequiresPermission() bool {
	return st.Category() == ScanCategoryActive
}

// IsPassive returns true if this is a passive/OSINT scan
func (st ScanType) IsPassive() bool {
	return st.Category() == ScanCategoryPassive
}

// IsActive returns true if this is an active/intrusive scan
func (st ScanType) IsActive() bool {
	return st.Category() == ScanCategoryActive
}

// Description returns a human-readable description of the scan type
func (st ScanType) Description() string {
	switch st {
	case ScanTypeAll:
		return "Run all available passive scans (DNS + WHOIS + Subdomain) (passive)"
	case ScanTypeDNS:
		return "DNS queries for A, AAAA, MX, NS, TXT, CNAME records (passive)"
	case ScanTypeWHOIS:
		return "WHOIS registration lookup (passive)"
	case ScanTypeSubdomain:
		return "Subdomain enumeration via DNS bruteforce (passive)"
	case ScanTypeCertTrans:
		return "Certificate Transparency log search (passive)"
	case ScanTypeASN:
		return "ASN and IP range lookup (passive)"
	case ScanTypeIP:
		return "IP geolocation and ASN lookup (passive)"
	case ScanTypePort:
		return "Port scanning for open services (⚠️ active - requires permission)"
	case ScanTypeSSL:
		return "SSL/TLS certificate probing (⚠️ active - requires permission)"
	case ScanTypeTech:
		return "Web technology stack detection (⚠️ active - requires permission)"
	default:
		return string(st)
	}
}

// IsValidScanStatus checks if the given scan status is valid
func IsValidScanStatus(s ScanStatus) bool {
	switch s {
	case ScanStatusPending, ScanStatusRunning, ScanStatusCompleted, ScanStatusFailed, ScanStatusPartial:
		return true
	}
	return false
}
