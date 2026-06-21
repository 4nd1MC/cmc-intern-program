package scanner

import (
	"mini-asm/internal/model"
	"testing"
)

func TestPortScanner_Authorization(t *testing.T) {
	s := NewPortScanner()

	// Unauthorized target
	asset := &model.Asset{
		Name: "google.com",
		Type: model.TypeDomain,
	}

	_, err := s.Scan(asset)
	if err == nil {
		t.Errorf("Expected unauthorized error for scanning google.com, got nil")
	}

	// Authorized target
	assetLocal := &model.Asset{
		Name: "127.0.0.1",
		Type: model.TypeIP,
	}

	_, err = s.Scan(assetLocal)
	if err != nil {
		t.Errorf("Expected no authorization error for scanning localhost, got: %v", err)
	}
}
