# ELK Stack Integration với gRPC Microservices: Từ Logging đến Monitoring

## 🎯 Giới thiệu

Trong thời đại microservices, việc theo dõi và giám sát hàng nghìn request mỗi giây từ nhiều service khác nhau trở thành một thách thức lớn. **ELK Stack** (Elasticsearch, Logstash, Kibana) đã trở thành giải pháp tiêu chuẩn cho centralized logging và real-time monitoring. Bài viết này sẽ chia sẻ kinh nghiệm tích hợp ELK Stack với gRPC metadata service, từ lý thuyết đến thực hành.

## 📚 ELK Stack là gì?

### Elasticsearch - Trái tim của hệ thống
**Elasticsearch** là một distributed search engine được xây dựng trên Apache Lucene. Điểm mạnh:
- **Full-text search** với tốc độ millisecond
- **Horizontal scaling** - dễ dàng mở rộng
- **Real-time indexing** - dữ liệu có thể search ngay sau khi được index
- **RESTful API** - tương tác qua HTTP requests

```json
// Example: Query logs từ một service cụ thể
{
  "query": {
    "bool": {
      "must": [
        {"term": {"service_name": "metadata-service"}},
        {"range": {"@timestamp": {"gte": "now-1h"}}}
      ]
    }
  }
}
```

### Logstash - Bộ xử lý dữ liệu
**Logstash** hoạt động theo mô hình **Input → Filter → Output**:
- **Input**: Nhận dữ liệu từ nhiều nguồn (TCP, UDP, files, beats...)
- **Filter**: Parse, transform, enrich dữ liệu
- **Output**: Gửi dữ liệu đến destination (Elasticsearch, files...)

```ruby
# Logstash pipeline configuration
input {
  tcp {
    port => 5000
    codec => json_lines
  }
}

filter {
  if [service_name] == "tracer" {
    mutate {
      add_tag => ["tracer_service"]
    }
  }
  
  date {
    match => ["@timestamp", "ISO8601"]
  }
}

output {
  elasticsearch {
    hosts => ["elasticsearch:9200"]
    index => "golang-logs-%{+YYYY.MM.dd}"
  }
}
```

### Kibana - Giao diện trực quan
**Kibana** cung cấp:
- **Discover**: Tìm kiếm và explore logs real-time
- **Visualizations**: Charts, graphs, maps
- **Dashboards**: Tổng hợp nhiều visualizations
- **Alerting**: Cảnh báo khi có anomalies

## 🏗️ Kiến trúc ELK trong gRPC Microservices

### Luồng dữ liệu

```mermaid
graph TB
    A[gRPC Client] -->|Request| B[gRPC Metadata Service]
    B -->|Structured Logs| C[Logrus Logger]
    C -->|TCP/JSON| D[Logstash]
    D -->|Processed Logs| E[Elasticsearch]
    E -->|Query/Visualize| F[Kibana Dashboard]
    
    B -->|Cross-Service Call| G[External gRPC Service]
    G -->|Response| B
    
    H[ELK Monitoring] -->|Health Checks| E
    H -->|Performance Metrics| D
```

### Structured Logging Strategy

Trong project này, chúng ta sử dụng **structured logging** với các service names đặc biệt:

#### 1. Service "tracer" - Metadata Operations
```go
// Log mỗi metadata operation với service_name = "tracer"
tracerFields := logrus.Fields{
    "service_name":     "tracer",
    "operation":        "STORE_METADATA",
    "metadata_id":      metadata.ID,
    "target_service":   metadata.ServiceName,
    "endpoint":         metadata.Endpoint,
    "method":           metadata.Method,
    "status_code":      metadata.StatusCode,
    "response_time_ms": metadata.ResponseTimeMs,
    "client_ip":        metadata.ClientIP,
}
```

#### 2. Cross-Service Logging
```go
// Log cross-service calls với target service info
tracerFields := logrus.Fields{
    "service_name":   "tracer",
    "operation":      "GET_EXTERNAL_METADATA", 
    "target_service": "auth-service",
    "source_service": "metadata-service",
    "duration":       "45.8ms",
    "status":         "success",
}
```

#### 3. gRPC Metadata Integration
```go
// Capture gRPC metadata và forward trong cross-service calls
func (s *MetadataServer) extractGRPCMetadata(ctx context.Context) map[string]string {
    grpcMD := make(map[string]string)
    
    if md, ok := metadata.FromIncomingContext(ctx); ok {
        for key, values := range md {
            if len(values) > 0 {
                grpcMD[key] = values[0]
            }
        }
    }
    
    return grpcMD
}
```

## 🔧 Implementation Chi tiết

### 1. ELK Logger với Logstash Hook

```go
type LogstashHook struct {
    host        string
    port        string
    serviceName string
}

func (hook *LogstashHook) Fire(entry *logrus.Entry) error {
    logEntry := LogstashEntry{
        Timestamp:   entry.Time,
        Level:       entry.Level.String(),
        Message:     entry.Message,
        Service:     hook.serviceName,
        Environment: getEnv("ENVIRONMENT", "development"),
        Fields:      make(map[string]interface{}),
    }
    
    // Add custom fields
    for k, v := range entry.Data {
        logEntry.Fields[k] = v
    }
    
    // Send to Logstash via TCP
    return hook.sendToLogstash(logEntry)
}
```

### 2. Multi-Service Architecture

#### Docker Compose Configuration
```yaml
version: '3.8'
services:
  elasticsearch:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.11.0
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
    ports:
      - "9200:9200"
      
  logstash:
    image: docker.elastic.co/logstash/logstash:8.11.0
    ports:
      - "5000:5000"  # TCP input for logs
      - "9600:9600"  # API endpoint
    volumes:
      - ./elk/logstash/pipeline:/usr/share/logstash/pipeline
      
  kibana:
    image: docker.elastic.co/kibana/kibana:8.11.0
    ports:
      - "5601:5601"
    environment:
      - ELASTICSEARCH_HOSTS=http://elasticsearch:9200
      
  metadata-service:
    build: .
    ports:
      - "50051:50051"
    environment:
      - LOGSTASH_HOST=logstash
      - LOGSTASH_PORT=5000
    depends_on:
      - logstash
```

### 3. Logstash Pipeline cho gRPC Logs

```ruby
input {
  tcp {
    port => 5000
    codec => json_lines
  }
}

filter {
  # Parse timestamp
  date {
    match => ["@timestamp", "ISO8601"]
  }
  
  # Add geoIP for client_ip
  if [fields][client_ip] {
    geoip {
      source => "[fields][client_ip]"
      target => "geoip"
    }
  }
  
  # Parse gRPC method
  if [fields][grpc_method] {
    grok {
      match => { "[fields][grpc_method]" => "/%{DATA:grpc_service}/%{DATA:grpc_method_name}" }
    }
  }
  
  # Enrich tracer logs
  if [fields][service_name] == "tracer" {
    mutate {
      add_tag => ["tracer", "metadata_operation"]
    }
    
    # Calculate response time categories
    if [fields][response_time_ms] {
      ruby {
        code => '
          response_time = event.get("[fields][response_time_ms]").to_f
          if response_time < 100
            event.set("[fields][response_category]", "fast")
          elsif response_time < 500
            event.set("[fields][response_category]", "normal") 
          else
            event.set("[fields][response_category]", "slow")
          end
        '
      }
    }
  }
  
  # Tag cross-service operations
  if [fields][target_service] {
    mutate {
      add_tag => ["cross_service"]
    }
  }
}

output {
  elasticsearch {
    hosts => ["elasticsearch:9200"]
    index => "golang-logs-%{+YYYY.MM.dd}"
  }
  
  # Debug output
  stdout {
    codec => rubydebug
  }
}
```

## 📊 Kibana Dashboards và Visualizations

### 1. gRPC Service Overview Dashboard

**Metrics bao gồm:**
- **Request Rate**: Số lượng gRPC calls per second
- **Response Time Distribution**: P50, P95, P99 latencies
- **Error Rate**: Percentage of failed requests
- **Top Endpoints**: Most frequently called methods

### 2. Cross-Service Communication Dashboard

**Visualizations:**
- **Service Dependency Map**: Network graph showing service connections
- **Cross-Service Latency**: Average response times between services
- **Service Health**: Success rates for each external service
- **Request Flow**: Sankey diagram showing request paths

### 3. Metadata Operations Dashboard

**Key Metrics:**
- **CRUD Operations**: Store/Get/Update/Delete ratios
- **Metadata Volume**: Number of metadata entries over time
- **Storage Performance**: Database operation latencies
- **Data Growth**: Metadata storage growth trends

### 4. Error Monitoring Dashboard

**Alert-worthy Metrics:**
- **Error Spike Detection**: Sudden increases in error rates
- **Service Downtime**: External service availability
- **Performance Degradation**: Response time anomalies
- **Resource Usage**: Memory, CPU, disk usage patterns

## 🔍 Advanced Queries và Use Cases

### 1. Debugging Cross-Service Issues

```json
// Tìm tất cả failed cross-service calls trong 1 giờ qua
{
  "query": {
    "bool": {
      "must": [
        {"term": {"fields.service_name": "tracer"}},
        {"exists": {"field": "fields.target_service"}},
        {"term": {"fields.status": "ERROR"}},
        {"range": {"@timestamp": {"gte": "now-1h"}}}
      ]
    }
  },
  "aggs": {
    "by_target_service": {
      "terms": {"field": "fields.target_service"}
    }
  }
}
```

### 2. Performance Analysis

```json
// Phân tích response time theo endpoint
{
  "query": {
    "bool": {
      "must": [
        {"term": {"fields.service_name": "tracer"}},
        {"term": {"fields.operation": "STORE_METADATA"}}
      ]
    }
  },
  "aggs": {
    "response_time_stats": {
      "stats": {"field": "fields.response_time_ms"}
    },
    "by_endpoint": {
      "terms": {"field": "fields.endpoint"},
      "aggs": {
        "avg_response_time": {
          "avg": {"field": "fields.response_time_ms"}
        }
      }
    }
  }
}
```

### 3. User Behavior Tracking

```json
// Track user patterns qua gRPC metadata
{
  "query": {
    "bool": {
      "must": [
        {"term": {"fields.service_name": "tracer"}},
        {"exists": {"field": "fields.grpc_user-id"}}
      ]
    }
  },
  "aggs": {
    "unique_users": {
      "cardinality": {"field": "fields.grpc_user-id"}
    },
    "user_activity": {
      "terms": {"field": "fields.grpc_user-id"},
      "aggs": {
        "operations": {
          "terms": {"field": "fields.operation"}
        }
      }
    }
  }
}
```

## 🚀 Performance Optimizations

### 1. Elasticsearch Tuning

```yaml
# elasticsearch.yml
cluster.name: "golang-elk-cluster"
node.name: "elk-node-1"

# Memory settings
bootstrap.memory_lock: true
ES_JAVA_OPTS: "-Xms2g -Xmx2g"

# Index settings
index.number_of_shards: 3
index.number_of_replicas: 1

# Refresh interval for better indexing performance
index.refresh_interval: 30s
```

### 2. Logstash Performance

```ruby
# logstash.yml
pipeline.workers: 4
pipeline.batch.size: 1000
pipeline.batch.delay: 50

# JVM settings
LS_JAVA_OPTS: "-Xmx1g -Xms1g"
```

### 3. Index Lifecycle Management

```json
// ILM Policy cho log rotation
{
  "policy": {
    "phases": {
      "hot": {
        "actions": {
          "rollover": {
            "max_size": "5GB",
            "max_age": "7d"
          }
        }
      },
      "warm": {
        "min_age": "7d",
        "actions": {
          "allocate": {
            "number_of_replicas": 0
          }
        }
      },
      "delete": {
        "min_age": "30d"
      }
    }
  }
}
```

## 📈 Monitoring và Alerting

### 1. Kibana Watcher Alerts

```json
// Alert khi error rate > 5%
{
  "trigger": {
    "schedule": {"interval": "1m"}
  },
  "input": {
    "search": {
      "request": {
        "search_type": "query_then_fetch",
        "indices": ["golang-logs-*"],
        "body": {
          "query": {
            "bool": {
              "must": [
                {"term": {"level": "error"}},
                {"range": {"@timestamp": {"gte": "now-5m"}}}
              ]
            }
          }
        }
      }
    }
  },
  "condition": {
    "compare": {
      "ctx.payload.hits.total": {"gt": 10}
    }
  },
  "actions": {
    "send_slack": {
      "webhook": {
        "url": "https://hooks.slack.com/...",
        "body": "Error spike detected: {{ctx.payload.hits.total}} errors in last 5 minutes"
      }
    }
  }
}
```

### 2. Custom Metrics Dashboard

```json
// Custom visualization cho business metrics
{
  "visualization": {
    "title": "Metadata Operations Trends",
    "type": "line",
    "params": {
      "grid": {"categoryLines": false, "style": {"color": "#eee"}},
      "categoryAxes": [{"id": "CategoryAxis-1", "type": "category", "position": "bottom"}],
      "valueAxes": [{"id": "ValueAxis-1", "name": "LeftAxis-1", "type": "value", "position": "left"}],
      "seriesParams": [{"data": {"id": "1"}, "type": "line", "mode": "normal"}]
    },
    "aggs": [
      {
        "id": "1",
        "type": "count",
        "schema": "metric",
        "params": {}
      },
      {
        "id": "2", 
        "type": "date_histogram",
        "schema": "segment",
        "params": {
          "field": "@timestamp",
          "interval": "auto",
          "customInterval": "2h",
          "min_doc_count": 1
        }
      },
      {
        "id": "3",
        "type": "terms", 
        "schema": "group",
        "params": {
          "field": "fields.operation",
          "size": 5,
          "order": "desc",
          "orderBy": "1"
        }
      }
    ]
  }
}
```

## 🛡️ Security và Best Practices

### 1. ELK Security

```yaml
# Enable X-Pack Security (Production)
xpack.security.enabled: true
xpack.security.transport.ssl.enabled: true
xpack.security.http.ssl.enabled: true

# Authentication
xpack.security.authc:
  realms:
    native:
      native1:
        order: 0
```

### 2. Log Sanitization

```go
// Sanitize sensitive data trước khi log
func sanitizeLogData(data map[string]interface{}) map[string]interface{} {
    sensitiveFields := []string{"password", "token", "api_key", "secret"}
    
    for _, field := range sensitiveFields {
        if _, exists := data[field]; exists {
            data[field] = "[REDACTED]"
        }
    }
    
    return data
}
```

### 3. Resource Limits

```yaml
# Docker Compose resource limits
services:
  elasticsearch:
    deploy:
      resources:
        limits:
          memory: 4G
          cpus: '2'
        reservations:
          memory: 2G
          cpus: '1'
```

## 🎯 Kết luận

ELK Stack integration với gRPC microservices mang lại những lợi ích to lớn:

### ✅ Lợi ích đạt được:
- **Centralized Logging**: Tất cả logs từ nhiều services tập trung một chỗ
- **Real-time Monitoring**: Giám sát performance và errors ngay lập tức
- **Cross-Service Tracing**: Theo dõi request flow qua nhiều services
- **Business Intelligence**: Insights từ metadata operations
- **Proactive Alerting**: Phát hiện và xử lý issues sớm

### 🚧 Challenges và Solutions:
- **Log Volume**: Sử dụng ILM và filtering để manage storage
- **Performance Impact**: Async logging và batching
- **Data Privacy**: Log sanitization và access controls
- **Maintenance**: Automated backups và monitoring

### 🔮 Future Enhancements:
- **Machine Learning**: Anomaly detection với Elasticsearch ML
- **Distributed Tracing**: Tích hợp với Jaeger hoặc Zipkin
- **APM Integration**: Elastic APM cho detailed performance monitoring
- **Log Correlation**: Advanced correlation analysis

ELK Stack không chỉ là công cụ logging mà còn là nền tảng cho observability và business intelligence trong microservices architecture. Với proper implementation và tuning, nó có thể transform cách chúng ta monitor và debug distributed systems.

---

**📚 References:**
- [Elasticsearch Official Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/)
- [Logstash Configuration Guide](https://www.elastic.co/guide/en/logstash/current/configuration.html)
- [Kibana User Guide](https://www.elastic.co/guide/en/kibana/current/)
- [gRPC Best Practices](https://grpc.io/docs/guides/)

**🔗 Project Repository:** [golang-elk-project](https://github.com/your-repo/golang-elk-project)

---

*Bài viết này được viết dựa trên kinh nghiệm thực tế từ việc implement ELK Stack cho gRPC metadata service. Nếu có câu hỏi hoặc muốn thảo luận thêm, hãy liên hệ qua [email/social media].* 