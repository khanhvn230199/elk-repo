package models

import (
	"time"
)

// Metadata represents the metadata and response data structure
type Metadata struct {
	ID             string            `json:"id" bson:"_id"`
	ServiceName    string            `json:"service_name" bson:"service_name"`
	Endpoint       string            `json:"endpoint" bson:"endpoint"`
	Method         string            `json:"method" bson:"method"`
	StatusCode     int32             `json:"status_code" bson:"status_code"`
	CreatedAt      time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at" bson:"updated_at"`
	Headers        map[string]string `json:"headers" bson:"headers"`
	QueryParams    map[string]string `json:"query_params" bson:"query_params"`
	RequestBody    string            `json:"request_body" bson:"request_body"`
	ResponseBody   string            `json:"response_body" bson:"response_body"`
	ResponseTimeMs int64             `json:"response_time_ms" bson:"response_time_ms"`
	ClientIP       string            `json:"client_ip" bson:"client_ip"`
	UserAgent      string            `json:"user_agent" bson:"user_agent"`
	CustomFields   map[string]string `json:"custom_fields" bson:"custom_fields"`
}

// MetadataFilter represents filters for querying metadata
type MetadataFilter struct {
	ServiceName string
	Endpoint    string
	Method      string
	FromDate    *time.Time
	ToDate      *time.Time
	Page        int32
	PageSize    int32
}

// MetadataStorage interface defines storage operations
type MetadataStorage interface {
	Store(metadata *Metadata) error
	GetByID(id string) (*Metadata, error)
	List(filter *MetadataFilter) ([]*Metadata, int32, error)
	Update(id string, updates map[string]interface{}) error
	Delete(id string) error
}
