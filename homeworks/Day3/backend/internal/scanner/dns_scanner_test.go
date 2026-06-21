package scanner

import (
	"mini-asm/internal/model"
	"testing"
)

func TestDNSScanner_Scan(t *testing.T) {
	s := NewDNSScanner()
	asset := &model.Asset{
		Name: "localhost",
		Type: model.TypeDomain,
	}

	records, err := s.Scan(asset)
	if err != nil {
		t.Fatalf("Failed to scan: %v", err)
	}

	if len(records) == 0 {
		t.Fatalf("Expected DNS records for localhost, got 0")
	}

	foundA := false
	for _, rec := range records {
		if rec.RecordType == "A" && rec.Value == "127.0.0.1" {
			foundA = true
			break
		}
	}

	if !foundA {
		t.Errorf("Expected A record pointing to 127.0.0.1 for localhost")
	}
}
