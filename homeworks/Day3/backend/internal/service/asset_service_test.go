package service

import (
	"mini-asm/internal/model"
	"mini-asm/internal/storage"
	"mini-asm/internal/storage/memory"
	"testing"
)

type MockStorage struct {
	storage.Storage
	assets map[string]*model.Asset
}

func (m *MockStorage) Create(asset *model.Asset) error {
	m.assets[asset.ID] = asset
	return nil
}

func (m *MockStorage) GetByID(id string) (*model.Asset, error) {
	a, ok := m.assets[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return a, nil
}

func TestAssetService_CreateAsset(t *testing.T) {
	mockStore := &MockStorage{assets: make(map[string]*model.Asset)}
	svc := NewAssetService(mockStore)

	asset, err := svc.CreateAsset("example.com", "domain", []string{"test"})
	if err != nil {
		t.Fatalf("Expected no error creating asset, got: %v", err)
	}

	if asset.Name != "example.com" {
		t.Errorf("Expected asset name to be 'example.com', got: %s", asset.Name)
	}

	if asset.Status != model.StatusActive {
		t.Errorf("Expected status to default to 'active', got: %s", asset.Status)
	}
}

func TestAssetService_Tags(t *testing.T) {
	store := memory.NewMemoryStorage()
	svc := NewAssetService(store)

	// Create assets with different tags
	a1, err := svc.CreateAsset("prod.com", "domain", []string{"production", "web"})
	if err != nil {
		t.Fatalf("Failed to create asset: %v", err)
	}
	_, err = svc.CreateAsset("staging.com", "domain", []string{"staging", "web"})
	if err != nil {
		t.Fatalf("Failed to create asset: %v", err)
	}

	// Verify tags are set
	if len(a1.Tags) != 2 || a1.Tags[0] != "production" {
		t.Errorf("Expected tags to contain production, got: %v", a1.Tags)
	}

	// Filter by tag "production"
	res, err := svc.ListAssets(storage.QueryParams{Tag: "production"})
	if err != nil {
		t.Fatalf("Failed to list assets: %v", err)
	}
	if len(res.Data) != 1 {
		t.Errorf("Expected 1 asset with tag production, got: %d", len(res.Data))
	}
	if res.Data[0].Name != "prod.com" {
		t.Errorf("Expected prod.com, got: %s", res.Data[0].Name)
	}

	// Update asset tags
	a1Updated, err := svc.UpdateAsset(a1.ID, "", "", "", []string{"prod-new"})
	if err != nil {
		t.Fatalf("Failed to update asset: %v", err)
	}
	if len(a1Updated.Tags) != 1 || a1Updated.Tags[0] != "prod-new" {
		t.Errorf("Expected tags to be updated to [prod-new], got: %v", a1Updated.Tags)
	}

	// Verify partial update keeps tags if nil is passed
	a1Partial, err := svc.UpdateAsset(a1.ID, "prod-rename.com", "", "", nil)
	if err != nil {
		t.Fatalf("Failed to update asset: %v", err)
	}
	if len(a1Partial.Tags) != 1 || a1Partial.Tags[0] != "prod-new" {
		t.Errorf("Expected tags to remain [prod-new] when nil passed, got: %v", a1Partial.Tags)
	}
}
