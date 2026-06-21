package service

import (
	"mini-asm/internal/model"
	"mini-asm/internal/storage"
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

	asset, err := svc.CreateAsset("example.com", "domain")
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
