1 – Giới thiệu ELK
+ ELK Stack = Elasticsearch + Logstash + Kibana
+ Mục tiêu:
+ Thu thập, xử lý, lưu trữ log tập trung
+ Tìm kiếm & phân tích dữ liệu nhanh
+ Trực quan hóa qua dashboard
+ Dùng nhiều trong: Monitoring, Debugging, Security, Business Insights


2 – Thành phần chính
2.1 Elasticsearch
+ Search engine phân tán, lưu trữ dữ liệu dạng JSON
+ Hỗ trợ full-text search, aggregation

2.2 Logstash
+ Pipeline xử lý dữ liệu (Input → Filter → Output)
+ Thu thập từ nhiều nguồn, parse, enrich, gửi sang Elasticsearch

2.3 Kibana
+ UI để tìm kiếm, phân tích, tạo dashboard từ dữ liệu trong Elasticsearch

3 – Kiến trúc ELK

[Nguồn dữ liệu: App, Filebeat, Metricbeat…]
           ↓
        Logstash
  (hoặc Beats gửi thẳng)
           ↓
     Elasticsearch
           ↓
        Kibana

4 – Luồng hoạt động
4.1 Thu thập log: App → Filebeat/Logstash

4.2 Xử lý log:
+ Parse JSON, CSV, syslog
+ Thêm metadata (hostname, geoIP…)

4.3 Lưu trữ & Index trong Elasticsearch

4.4Truy vấn & trực quan hóa qua Kibana

5 – Ưu điểm ELK
+ Tìm kiếm nhanh (Elasticsearch = Lucene)
+ Dễ mở rộng (scale out)
+ Tích hợp nhiều nguồn log
+ Dashboard realtime
+ Hỗ trợ phân quyền (X-Pack)



### Define 


| Thuật ngữ          | Định nghĩa                                                             |
| ------------------ | ---------------------------------------------------------------------- |
| **Index**          | Tập hợp document có cấu trúc tương tự nhau (giống database trong SQL). |
| **Document**       | Một bản ghi dữ liệu JSON trong index (giống row trong SQL).            |
| **Field**          | Một thuộc tính của document (giống column trong SQL).                  |
| **Mapping**        | Định nghĩa kiểu dữ liệu của field (string, number, date…).             |
| **Analyzer**       | Bộ xử lý text trước khi lưu/tìm kiếm (lowercase, stop words…).         |
| **Token**          | Từ hoặc cụm từ sau khi text được phân tích.                            |
| **Inverted Index** | Cấu trúc dữ liệu lưu danh sách document chứa token cụ thể.             |
| **Shard**          | Một phần dữ liệu của index, giúp Elasticsearch phân tán dữ liệu.       |
| **Replica**        | Bản sao của shard để dự phòng và tăng tốc query.                       |
| **\_score**        | Điểm đánh giá mức độ liên quan của document với query.                 |




3. Các loại Query

| Loại query            | Đặc điểm                                                | Khi nào dùng                         |
| --------------------- | ------------------------------------------------------- | ------------------------------------ |
| **match**             | Phân tích text (tokenize) trước khi search              | Tìm kiếm toàn văn (full-text search) |
| **match\_phrase**     | Giữ nguyên cụm từ, tìm chính xác thứ tự                 | Tìm câu hoặc cụm từ chính xác        |
| **term**              | Không phân tích text, so khớp chính xác                 | Tìm giá trị keyword (case-sensitive) |
| **terms**             | So khớp nhiều giá trị chính xác                         | Tìm theo danh sách ID, tag           |
| **range**             | So sánh >, <, >=, <=                                    | Lọc số, ngày tháng                   |
| **bool**              | Kết hợp các query con (must, should, must\_not, filter) | Truy vấn phức hợp                    |
| **wildcard / regexp** | Tìm theo pattern                                        | Khi không biết chính xác từ          |
