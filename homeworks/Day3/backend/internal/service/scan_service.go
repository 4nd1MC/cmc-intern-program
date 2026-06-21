package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"mini-asm/internal/model"
	"mini-asm/internal/scanner"
	"mini-asm/internal/storage"

	"github.com/google/uuid"
)

// ScanService handles scan operations
type ScanService struct {
	storage          storage.Storage
	scanStorage      storage.ScanStorage
	dnsScanner       *scanner.DNSScanner
	whoisScanner     *scanner.WHOISScanner
	subdomainScanner *scanner.SubdomainScanner
	ipScanner        *scanner.IPScanner
	portScanner      *scanner.PortScanner
	sslScanner       *scanner.SSLScanner
	techScanner      *scanner.TechScanner
}

// NewScanService creates a new scan service instance
func NewScanService(store storage.Storage, scanStore storage.ScanStorage) (*ScanService, error) {
	subdomainScanner, err := scanner.NewSubdomainScanner()
	if err != nil {
		return nil, fmt.Errorf("failed to create subdomain scanner: %w", err)
	}

	return &ScanService{
		storage:          store,
		scanStorage:      scanStore,
		dnsScanner:       scanner.NewDNSScanner(),
		whoisScanner:     scanner.NewWHOISScanner(),
		subdomainScanner: subdomainScanner,
		ipScanner:        scanner.NewIPScanner(),
		portScanner:      scanner.NewPortScanner(),
		sslScanner:       scanner.NewSSLScanner(),
		techScanner:      scanner.NewTechScanner(),
	}, nil
}

// StartScan initiates a scan for an asset asynchronously
func (s *ScanService) StartScan(assetID string, scanType model.ScanType) (*model.ScanJob, error) {
	asset, err := s.storage.GetByID(assetID)
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	if !model.IsValidScanType(scanType) {
		return nil, fmt.Errorf("invalid scan type: %s", scanType)
	}

	now := time.Now()
	job := &model.ScanJob{
		ID:        uuid.New().String(),
		AssetID:   assetID,
		ScanType:  scanType,
		Status:    model.ScanStatusPending,
		StartedAt: now,
		CreatedAt: now,
	}

	if err := s.scanStorage.CreateScanJob(job); err != nil {
		return nil, fmt.Errorf("failed to create scan job: %w", err)
	}

	// Async execution
	go s.performScan(asset, job)

	return job, nil
}

// performScan executes scanning in the background
func (s *ScanService) performScan(asset *model.Asset, job *model.ScanJob) {
	job.Status = model.ScanStatusRunning
	s.scanStorage.UpdateScanJob(job)

	var err error
	switch job.ScanType {
	case model.ScanTypeAll:
		err = s.performAllScans(asset, job)
	case model.ScanTypeDNS:
		err = s.performDNSScan(asset, job)
	case model.ScanTypeWHOIS:
		err = s.performWHOISScan(asset, job)
	case model.ScanTypeSubdomain:
		err = s.performSubdomainScan(asset, job)
	case model.ScanTypeIP:
		err = s.performIPScan(asset, job)
	case model.ScanTypePort:
		err = s.performPortScan(asset, job)
	case model.ScanTypeSSL:
		err = s.performSSLScan(asset, job)
	case model.ScanTypeTech:
		err = s.performTechScan(asset, job)
	default:
		err = fmt.Errorf("unsupported scan type: %s", job.ScanType)
	}

	now := time.Now()
	job.EndedAt = &now

	if err != nil {
		job.Status = model.ScanStatusFailed
		job.Error = err.Error()
	} else {
		if job.Results == 0 {
			job.Status = model.ScanStatusPartial
			job.Error = "no results found"
		} else {
			job.Status = model.ScanStatusCompleted
		}
	}

	s.scanStorage.UpdateScanJob(job)
}

func (s *ScanService) performDNSScan(asset *model.Asset, job *model.ScanJob) error {
	records, err := s.dnsScanner.Scan(asset)
	if err != nil {
		return fmt.Errorf("DNS scan failed: %w", err)
	}

	for _, record := range records {
		record.ID = uuid.New().String()
		record.AssetID = asset.ID
		record.ScanJobID = job.ID
		record.CreatedAt = time.Now()

		if err := s.scanStorage.CreateDNSRecord(record); err != nil {
			return fmt.Errorf("failed to save DNS record: %w", err)
		}
	}

	job.Results = len(records)
	return nil
}

func (s *ScanService) performWHOISScan(asset *model.Asset, job *model.ScanJob) error {
	record, err := s.whoisScanner.Scan(asset)
	if err != nil {
		return fmt.Errorf("WHOIS scan failed: %w", err)
	}

	record.ID = uuid.New().String()
	record.AssetID = asset.ID
	record.ScanJobID = job.ID
	record.CreatedAt = time.Now()

	if err := s.scanStorage.CreateWHOISRecord(record); err != nil {
		return fmt.Errorf("failed to save WHOIS record: %w", err)
	}

	job.Results = 1
	return nil
}

func (s *ScanService) performSubdomainScan(asset *model.Asset, job *model.ScanJob) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	subdomains, err := s.subdomainScanner.Scan(asset, ctx)
	if err != nil {
		return fmt.Errorf("subdomain scan failed: %w", err)
	}

	for _, subdomain := range subdomains {
		subdomain.ID = uuid.New().String()
		subdomain.AssetID = asset.ID
		subdomain.ScanJobID = job.ID
		subdomain.CreatedAt = time.Now()

		if err := s.scanStorage.CreateSubdomain(subdomain); err != nil {
			return fmt.Errorf("failed to save subdomain: %w", err)
		}
	}

	job.Results = len(subdomains)
	return nil
}

func (s *ScanService) performIPScan(asset *model.Asset, job *model.ScanJob) error {
	res, err := s.ipScanner.Scan(asset)
	if err != nil {
		return err
	}
	if err := s.saveGenericResult(asset.ID, job.ID, model.ScanTypeIP, res); err != nil {
		return err
	}
	job.Results = 1
	return nil
}

func (s *ScanService) performPortScan(asset *model.Asset, job *model.ScanJob) error {
	res, err := s.portScanner.Scan(asset)
	if err != nil {
		return err
	}
	if err := s.saveGenericResult(asset.ID, job.ID, model.ScanTypePort, res); err != nil {
		return err
	}
	job.Results = len(res.OpenPorts)
	return nil
}

func (s *ScanService) performSSLScan(asset *model.Asset, job *model.ScanJob) error {
	res, err := s.sslScanner.Scan(asset)
	if err != nil {
		return err
	}
	if err := s.saveGenericResult(asset.ID, job.ID, model.ScanTypeSSL, res); err != nil {
		return err
	}
	job.Results = 1
	return nil
}

func (s *ScanService) performTechScan(asset *model.Asset, job *model.ScanJob) error {
	res, err := s.techScanner.Scan(asset)
	if err != nil {
		return err
	}
	if err := s.saveGenericResult(asset.ID, job.ID, model.ScanTypeTech, res); err != nil {
		return err
	}
	job.Results = len(res.Technologies)
	return nil
}

func (s *ScanService) saveGenericResult(assetID, jobID string, scanType model.ScanType, data interface{}) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal scan result: %w", err)
	}
	result := &model.GenericScanResult{
		ID:        uuid.New().String(),
		AssetID:   assetID,
		ScanJobID: jobID,
		ScanType:  scanType,
		Data:      bytes,
		CreatedAt: time.Now(),
	}
	return s.scanStorage.BatchCreateScanResults([]*model.GenericScanResult{result})
}

func (s *ScanService) performAllScans(asset *model.Asset, job *model.ScanJob) error {
	totalResults := 0
	var errors []string

	if err := s.performDNSScan(asset, job); err == nil {
		totalResults += job.Results
	} else {
		errors = append(errors, err.Error())
	}
	job.Results = 0

	if err := s.performWHOISScan(asset, job); err == nil {
		totalResults += job.Results
	} else {
		errors = append(errors, err.Error())
	}
	job.Results = 0

	if err := s.performSubdomainScan(asset, job); err == nil {
		totalResults += job.Results
	} else {
		errors = append(errors, err.Error())
	}

	job.Results = totalResults
	if len(errors) == 3 {
		return fmt.Errorf("all scans failed: %v", errors)
	}
	return nil
}

// GetScanJob retrieves a scan job by ID
func (s *ScanService) GetScanJob(jobID string) (*model.ScanJob, error) {
	return s.scanStorage.GetScanJob(jobID)
}

// ListScanJobs retrieves all scan jobs for an asset
func (s *ScanService) ListScanJobs(assetID string) ([]*model.ScanJob, error) {
	if _, err := s.storage.GetByID(assetID); err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}
	return s.scanStorage.ListScanJobsByAsset(assetID)
}

// GetScanResults retrieves results for a scan job
func (s *ScanService) GetScanResults(jobID string) (interface{}, error) {
	job, err := s.scanStorage.GetScanJob(jobID)
	if err != nil {
		return nil, fmt.Errorf("scan job not found: %w", err)
	}

	switch job.ScanType {
	case model.ScanTypeAll:
		dnsRecords, _ := s.scanStorage.GetDNSRecordsByScan(jobID)
		whoisRecords, _ := s.scanStorage.GetWHOISRecordsByScan(jobID)
		subdomains, _ := s.scanStorage.GetSubdomainsByScan(jobID)
		return map[string]interface{}{
			"dns_records":   dnsRecords,
			"whois_records": whoisRecords,
			"subdomains":    subdomains,
		}, nil
	case model.ScanTypeDNS:
		return s.scanStorage.GetDNSRecordsByScan(jobID)
	case model.ScanTypeWHOIS:
		return s.scanStorage.GetWHOISRecordsByScan(jobID)
	case model.ScanTypeSubdomain:
		return s.scanStorage.GetSubdomainsByScan(jobID)
	case model.ScanTypeIP, model.ScanTypePort, model.ScanTypeSSL, model.ScanTypeTech:
		return s.scanStorage.GetScanResultsByScan(jobID)
	default:
		return nil, fmt.Errorf("unsupported scan type: %s", job.ScanType)
	}
}

// GetAssetSubdomains retrieves all subdomains for an asset
func (s *ScanService) GetAssetSubdomains(assetID string) ([]*model.Subdomain, error) {
	return s.scanStorage.GetSubdomainsByAsset(assetID)
}

// GetAssetDNSRecords retrieves all DNS records for an asset
func (s *ScanService) GetAssetDNSRecords(assetID string) ([]*model.DNSRecord, error) {
	return s.scanStorage.GetDNSRecordsByAsset(assetID)
}

// GetAssetWHOIS retrieves the latest WHOIS record for an asset
func (s *ScanService) GetAssetWHOIS(assetID string) (*model.WHOISRecord, error) {
	return s.scanStorage.GetWHOISRecordByAsset(assetID)
}

// GetAssetAllScanResults retrieves ALL scan results for an asset
func (s *ScanService) GetAssetAllScanResults(assetID string) (map[string]interface{}, error) {
	if _, err := s.storage.GetByID(assetID); err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	dnsRecords, _ := s.scanStorage.GetDNSRecordsByAsset(assetID)
	whoisRecord, _ := s.scanStorage.GetWHOISRecordByAsset(assetID)
	subdomains, _ := s.scanStorage.GetSubdomainsByAsset(assetID)
	genericResults, _ := s.scanStorage.GetScanResultsByAsset(assetID)

	return map[string]interface{}{
		"dns_records":     dnsRecords,
		"whois_records":   whoisRecord,
		"subdomains":      subdomains,
		"generic_results": genericResults,
	}, nil
}

// DemoSyncVsAsync runs DNS, WHOIS, and Subdomain scans sync vs async
func (s *ScanService) DemoSyncVsAsync(assetID string) error {
	asset, err := s.storage.GetByID(assetID)
	if err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	log.Printf("🔴 Sync vs Async Demo starting for %s", asset.Name)

	// Sync execution
	syncStart := time.Now()
	s.performDNSScan(asset, &model.ScanJob{ID: uuid.New().String(), AssetID: assetID})
	s.performWHOISScan(asset, &model.ScanJob{ID: uuid.New().String(), AssetID: assetID})
	s.performSubdomainScan(asset, &model.ScanJob{ID: uuid.New().String(), AssetID: assetID})
	syncDuration := time.Since(syncStart)

	// Async execution
	asyncStart := time.Now()
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		s.performDNSScan(asset, &model.ScanJob{ID: uuid.New().String(), AssetID: assetID})
	}()
	go func() {
		defer wg.Done()
		s.performWHOISScan(asset, &model.ScanJob{ID: uuid.New().String(), AssetID: assetID})
	}()
	go func() {
		defer wg.Done()
		s.performSubdomainScan(asset, &model.ScanJob{ID: uuid.New().String(), AssetID: assetID})
	}()
	wg.Wait()
	asyncDuration := time.Since(asyncStart)

	log.Printf("⏱️ Sequential scan duration: %v", syncDuration)
	log.Printf("⏱️ Concurrent scan duration: %v", asyncDuration)

	return nil
}
