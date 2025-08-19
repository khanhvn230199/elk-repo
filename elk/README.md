# ELK Stack Setup

Elasticsearch, Logstash, và Kibana stack để log monitoring và analytics.

## Cấu trúc thư mục

```
ELK/
├── docker-compose.yml          # Docker compose configuration
├── logstash/
│   ├── config/
│   │   └── logstash.yml       # Logstash configuration  
│   └── pipeline/
│       └── logstash.conf      # Log processing pipeline
└── README.md                  # Hướng dẫn này
```

## Khởi chạy

### 1. Start ELK Stack
```bash
cd ELK
docker-compose up -d
```

### 2. Kiểm tra services
```bash
# Check all services
docker-compose ps

# Check logs
docker-compose logs -f elasticsearch
docker-compose logs -f logstash  
docker-compose logs -f kibana
```

### 3. Access URLs
- **Elasticsearch**: http://localhost:9200
- **Kibana**: http://localhost:5601
- **Logstash**: 
  - TCP: localhost:5000
  - UDP: localhost:5000
  - Beats: localhost:5044

## Gửi logs đến Logstash

### Via TCP (JSON format)
```bash
echo '{"message": "Test log message", "level": "INFO", "service": "my-app"}' | nc localhost 5000
```

### Via HTTP (từ Go application)
```go
import (
    "bytes"
    "encoding/json"
    "net/http"
)

type LogEntry struct {
    Message string `json:"message"`
    Level   string `json:"level"`
    Service string `json:"service"`
}

func sendLog(entry LogEntry) {
    jsonData, _ := json.Marshal(entry)
    http.Post("http://localhost:5000", "application/json", bytes.NewBuffer(jsonData))
}
```

## Cấu hình Index Patterns trong Kibana

1. Mở Kibana: http://localhost:5601
2. Vào **Stack Management** > **Index Patterns**
3. Tạo index pattern: `logs-*`
4. Chọn time field: `@timestamp`

## Dừng services
```bash
docker-compose down

# Xóa volumes (careful!)
docker-compose down -v
```

## Troubleshooting

### Elasticsearch không start
- Kiểm tra memory: cần ít nhất 4GB RAM
- Tăng vm.max_map_count:
  ```bash
  sudo sysctl -w vm.max_map_count=262144
  ```

### Logstash không nhận logs
- Kiểm tra port đã mở: `netstat -ln | grep 5000`
- Check logstash logs: `docker-compose logs logstash`

### Kibana không connect được Elasticsearch
- Đợi Elasticsearch start xong (1-2 phút)
- Kiểm tra network connectivity giữa containers 