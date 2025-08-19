package storage

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"golang-elk-project/pkg/models"

	"github.com/google/uuid"
)

// MemoryStorage implements MetadataStorage interface using in-memory storage
type MemoryStorage struct {
	data map[string]*models.Metadata
	mu   sync.RWMutex
}

// NewMemoryStorage creates a new in-memory storage instance
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string]*models.Metadata),
	}
}

// Store saves metadata to memory storage
func (s *MemoryStorage) Store(metadata *models.Metadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if metadata.ID == "" {
		metadata.ID = uuid.New().String()
	}

	now := time.Now()
	if metadata.CreatedAt.IsZero() {
		metadata.CreatedAt = now
	}
	metadata.UpdatedAt = now

	s.data[metadata.ID] = metadata
	return nil
}

// GetByID retrieves metadata by ID
func (s *MemoryStorage) GetByID(id string) (*models.Metadata, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	metadata, exists := s.data[id]
	if !exists {
		return nil, fmt.Errorf("metadata with ID %s not found", id)
	}

	return metadata, nil
}

// List retrieves metadata with filtering and pagination
func (s *MemoryStorage) List(filter *models.MetadataFilter) ([]*models.Metadata, int32, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []*models.Metadata

	// Filter data
	for _, metadata := range s.data {
		if s.matchesFilter(metadata, filter) {
			filtered = append(filtered, metadata)
		}
	}

	// Sort by created_at (newest first)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	totalCount := int32(len(filtered))

	// Apply pagination
	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	start := (filter.Page - 1) * filter.PageSize
	end := start + filter.PageSize

	if start >= totalCount {
		return []*models.Metadata{}, totalCount, nil
	}

	if end > totalCount {
		end = totalCount
	}

	result := filtered[start:end]
	return result, totalCount, nil
}

// Update modifies existing metadata
func (s *MemoryStorage) Update(id string, updates map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	metadata, exists := s.data[id]
	if !exists {
		return fmt.Errorf("metadata with ID %s not found", id)
	}

	// Apply updates
	for key, value := range updates {
		switch key {
		case "response_body":
			if v, ok := value.(string); ok {
				metadata.ResponseBody = v
			}
		case "custom_fields":
			if v, ok := value.(map[string]string); ok {
				if metadata.CustomFields == nil {
					metadata.CustomFields = make(map[string]string)
				}
				for k, val := range v {
					metadata.CustomFields[k] = val
				}
			}
		}
	}

	metadata.UpdatedAt = time.Now()
	return nil
}

// Delete removes metadata by ID
func (s *MemoryStorage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[id]; !exists {
		return fmt.Errorf("metadata with ID %s not found", id)
	}

	delete(s.data, id)
	return nil
}

// matchesFilter checks if metadata matches the given filter
func (s *MemoryStorage) matchesFilter(metadata *models.Metadata, filter *models.MetadataFilter) bool {
	if filter.ServiceName != "" && metadata.ServiceName != filter.ServiceName {
		return false
	}

	if filter.Endpoint != "" && metadata.Endpoint != filter.Endpoint {
		return false
	}

	if filter.Method != "" && metadata.Method != filter.Method {
		return false
	}

	if filter.FromDate != nil && metadata.CreatedAt.Before(*filter.FromDate) {
		return false
	}

	if filter.ToDate != nil && metadata.CreatedAt.After(*filter.ToDate) {
		return false
	}

	return true
}
