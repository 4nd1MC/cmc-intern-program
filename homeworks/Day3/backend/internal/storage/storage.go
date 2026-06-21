package storage

import "mini-asm/internal/model"

// QueryParams contains all query parameters for listing assets
type QueryParams struct {
	// Pagination
	Page     int
	PageSize int

	// Filtering
	Type   string
	Status string
	Search string
	Tag    string

	// Sorting
	SortBy    string
	SortOrder string
}

// PaginatedResult contains paginated data and metadata
type PaginatedResult struct {
	Data       []*model.Asset `json:"data"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// Storage defines the interface for data access operations
type Storage interface {
	Create(asset *model.Asset) error
	GetAll(params QueryParams) (*PaginatedResult, error)
	GetByID(id string) (*model.Asset, error)
	Update(id string, asset *model.Asset) error
	Delete(id string) error
	Count(params QueryParams) (int64, error)

	// Day 3 Homework additions
	BatchCreate(assets []*model.Asset) error
	BatchDelete(ids []string) (*model.BatchDeleteResult, error)
	Stats() (*model.AssetStats, error)
}

// ScanStorage defines the interface for scan-related data access operations
type ScanStorage interface {
	// Scan Job operations
	CreateScanJob(job *model.ScanJob) error
	GetScanJob(id string) (*model.ScanJob, error)
	UpdateScanJob(job *model.ScanJob) error
	ListScanJobsByAsset(assetID string) ([]*model.ScanJob, error)

	// Subdomain operations
	CreateSubdomain(subdomain *model.Subdomain) error
	GetSubdomainsByAsset(assetID string) ([]*model.Subdomain, error)
	GetSubdomainsByScan(scanJobID string) ([]*model.Subdomain, error)

	// DNS Record operations
	CreateDNSRecord(record *model.DNSRecord) error
	GetDNSRecordsByAsset(assetID string) ([]*model.DNSRecord, error)
	GetDNSRecordsByScan(scanJobID string) ([]*model.DNSRecord, error)

	// WHOIS Record operations
	CreateWHOISRecord(record *model.WHOISRecord) error
	GetWHOISRecordByAsset(assetID string) (*model.WHOISRecord, error)
	GetWHOISRecordsByScan(scanJobID string) ([]*model.WHOISRecord, error)

	// Generic Scan Results operations (Day 3 Homework additions)
	BatchCreateScanResults(results []*model.GenericScanResult) error
	GetScanResultsByScan(scanJobID string) ([]*model.GenericScanResult, error)
	GetScanResultsByAsset(assetID string) ([]*model.GenericScanResult, error)
}
