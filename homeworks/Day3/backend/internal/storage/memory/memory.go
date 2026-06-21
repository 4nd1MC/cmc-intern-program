package memory

import (
	"mini-asm/internal/model"
	"mini-asm/internal/storage"
	"sort"
	"strings"
	"sync"
	"time"
)

type MemoryStorage struct {
	assets       map[string]*model.Asset
	scanJobs     map[string]*model.ScanJob
	subdomains   map[string]*model.Subdomain
	dnsRecords   map[string]*model.DNSRecord
	whoisRecords map[string]*model.WHOISRecord
	scanResults  map[string]*model.GenericScanResult
	mu           sync.RWMutex
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		assets:       make(map[string]*model.Asset),
		scanJobs:     make(map[string]*model.ScanJob),
		subdomains:   make(map[string]*model.Subdomain),
		dnsRecords:   make(map[string]*model.DNSRecord),
		whoisRecords: make(map[string]*model.WHOISRecord),
		scanResults:  make(map[string]*model.GenericScanResult),
	}
}

// Storage Interface Implementation

func (m *MemoryStorage) Create(asset *model.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.assets[asset.ID] = asset
	return nil
}

func (m *MemoryStorage) GetAll(params storage.QueryParams) (*storage.PaginatedResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var filtered []*model.Asset
	for _, asset := range m.assets {
		if params.Type != "" && asset.Type != params.Type {
			continue
		}
		if params.Status != "" && asset.Status != params.Status {
			continue
		}
		if params.Search != "" && !strings.Contains(strings.ToLower(asset.Name), strings.ToLower(params.Search)) {
			continue
		}
		if params.Tag != "" {
			found := false
			for _, t := range asset.Tags {
				if t == params.Tag {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		filtered = append(filtered, asset)
	}

	// Sort
	sortBy := params.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := strings.ToLower(params.SortOrder)

	sort.Slice(filtered, func(i, j int) bool {
		var valI, valJ interface{}
		switch sortBy {
		case "name":
			valI, valJ = filtered[i].Name, filtered[j].Name
		case "type":
			valI, valJ = filtered[i].Type, filtered[j].Type
		case "status":
			valI, valJ = filtered[i].Status, filtered[j].Status
		case "updated_at":
			valI, valJ = filtered[i].UpdatedAt, filtered[j].UpdatedAt
		default:
			valI, valJ = filtered[i].CreatedAt, filtered[j].CreatedAt
		}

		if sortOrder == "asc" {
			switch v := valI.(type) {
			case string:
				return v < valJ.(string)
			case time.Time:
				return v.Before(valJ.(time.Time))
			}
		} else {
			switch v := valI.(type) {
			case string:
				return v > valJ.(string)
			case time.Time:
				return v.After(valJ.(time.Time))
			}
		}
		return false
	})

	total := int64(len(filtered))
	page := params.Page
	if page <= 0 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	start := (page - 1) * pageSize
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}

	data := filtered[start:end]
	totalPages := len(filtered) / pageSize
	if len(filtered)%pageSize != 0 {
		totalPages++
	}

	return &storage.PaginatedResult{
		Data:       data,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (m *MemoryStorage) GetByID(id string) (*model.Asset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	asset, exists := m.assets[id]
	if !exists {
		return nil, model.ErrNotFound
	}
	return asset, nil
}

func (m *MemoryStorage) Update(id string, asset *model.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.assets[id]; !exists {
		return model.ErrNotFound
	}
	m.assets[id] = asset
	return nil
}

func (m *MemoryStorage) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.assets[id]; !exists {
		return model.ErrNotFound
	}
	delete(m.assets, id)
	return nil
}

func (m *MemoryStorage) Count(params storage.QueryParams) (int64, error) {
	res, err := m.GetAll(params)
	if err != nil {
		return 0, err
	}
	return res.Total, nil
}

func (m *MemoryStorage) BatchCreate(assets []*model.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, asset := range assets {
		m.assets[asset.ID] = asset
	}
	return nil
}

func (m *MemoryStorage) BatchDelete(ids []string) (*model.BatchDeleteResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	deleted := 0
	notFound := 0
	for _, id := range ids {
		if _, exists := m.assets[id]; exists {
			delete(m.assets, id)
			deleted++
		} else {
			notFound++
		}
	}
	return &model.BatchDeleteResult{Deleted: deleted, NotFound: notFound}, nil
}

func (m *MemoryStorage) Stats() (*model.AssetStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	byType := make(map[string]int)
	byStatus := make(map[string]int)
	for _, asset := range m.assets {
		byType[asset.Type]++
		byStatus[asset.Status]++
	}
	return &model.AssetStats{
		Total:    len(m.assets),
		ByType:   byType,
		ByStatus: byStatus,
	}, nil
}

// ScanStorage Interface Implementation

func (m *MemoryStorage) CreateScanJob(job *model.ScanJob) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.scanJobs[job.ID] = job
	return nil
}

func (m *MemoryStorage) GetScanJob(id string) (*model.ScanJob, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, exists := m.scanJobs[id]
	if !exists {
		return nil, model.ErrNotFound
	}
	return job, nil
}

func (m *MemoryStorage) UpdateScanJob(job *model.ScanJob) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.scanJobs[job.ID] = job
	return nil
}

func (m *MemoryStorage) ListScanJobsByAsset(assetID string) ([]*model.ScanJob, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.ScanJob
	for _, job := range m.scanJobs {
		if job.AssetID == assetID {
			list = append(list, job)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	return list, nil
}

func (m *MemoryStorage) CreateSubdomain(subdomain *model.Subdomain) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subdomains[subdomain.ID] = subdomain
	return nil
}

func (m *MemoryStorage) GetSubdomainsByAsset(assetID string) ([]*model.Subdomain, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.Subdomain
	for _, sub := range m.subdomains {
		if sub.AssetID == assetID {
			list = append(list, sub)
		}
	}
	return list, nil
}

func (m *MemoryStorage) GetSubdomainsByScan(scanJobID string) ([]*model.Subdomain, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.Subdomain
	for _, sub := range m.subdomains {
		if sub.ScanJobID == scanJobID {
			list = append(list, sub)
		}
	}
	return list, nil
}

func (m *MemoryStorage) CreateDNSRecord(record *model.DNSRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dnsRecords[record.ID] = record
	return nil
}

func (m *MemoryStorage) GetDNSRecordsByAsset(assetID string) ([]*model.DNSRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.DNSRecord
	for _, rec := range m.dnsRecords {
		if rec.AssetID == assetID {
			list = append(list, rec)
		}
	}
	return list, nil
}

func (m *MemoryStorage) GetDNSRecordsByScan(scanJobID string) ([]*model.DNSRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.DNSRecord
	for _, rec := range m.dnsRecords {
		if rec.ScanJobID == scanJobID {
			list = append(list, rec)
		}
	}
	return list, nil
}

func (m *MemoryStorage) CreateWHOISRecord(record *model.WHOISRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.whoisRecords[record.ID] = record
	return nil
}

func (m *MemoryStorage) GetWHOISRecordByAsset(assetID string) (*model.WHOISRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var latest *model.WHOISRecord
	for _, w := range m.whoisRecords {
		if w.AssetID == assetID {
			if latest == nil || w.CreatedAt.After(latest.CreatedAt) {
				latest = w
			}
		}
	}
	if latest == nil {
		return nil, model.ErrNotFound
	}
	return latest, nil
}

func (m *MemoryStorage) GetWHOISRecordsByScan(scanJobID string) ([]*model.WHOISRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.WHOISRecord
	for _, w := range m.whoisRecords {
		if w.ScanJobID == scanJobID {
			list = append(list, w)
		}
	}
	return list, nil
}

// Generic Scan Results implementations

func (m *MemoryStorage) BatchCreateScanResults(results []*model.GenericScanResult) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, res := range results {
		m.scanResults[res.ID] = res
	}
	return nil
}

func (m *MemoryStorage) GetScanResultsByScan(scanJobID string) ([]*model.GenericScanResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.GenericScanResult
	for _, res := range m.scanResults {
		if res.ScanJobID == scanJobID {
			list = append(list, res)
		}
	}
	return list, nil
}

func (m *MemoryStorage) GetScanResultsByAsset(assetID string) ([]*model.GenericScanResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*model.GenericScanResult
	for _, res := range m.scanResults {
		if res.AssetID == assetID {
			list = append(list, res)
		}
	}
	return list, nil
}
