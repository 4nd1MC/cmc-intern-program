# Homework Submission - Day 3

**Họ tên:** Nguyễn Văn A (CMC Intern)

## Các bài đã hoàn thành

- [x] Bài 1: Migrate sang Database (PostgreSQL với automatic inline migrations)
- [x] Bài 2: Mở rộng Scan API (IP Geolocation/ASN, TCP connect Port scan với worker pool & loopback validation, SSL/TLS scan, Technology stack detection)
- [x] Bài 3: Viết Unit Tests (các file test cho scanner và service)
- [x] Bài 4: Tích hợp Frontend (Cập nhật React dashboard hiển thị statistics, cho phép kích hoạt active/passive scans, và có visualizers chi tiết cho IP, Port, SSL, Tech scan)
- [x] Bài 6: Deploy với Docker Compose (Bonus - Cấu hình docker-compose.yml hoàn chỉnh chạy Postgres db, Go backend và React frontend)

## Link Repository

[Link GitHub repository - cmc-intern-program](https://github.com/dinhmanhtan/cmc-intern-program)

---

## Chi tiết triển khai & Kiểm tra

### 1. Database Migration
Dữ liệu lưu trữ được chuyển hoàn toàn sang PostgreSQL. Migrations được viết dưới dạng các file `.up.sql` và tự động áp dụng trực tiếp khi server khởi động (Go backend inline migrations).
- Cấu hình database kết nối thông qua biến môi trường hoặc defaults trong `config.go`.
- Kiểm tra tính bền vững: Restart Go server hoặc DB container, dữ liệu vẫn được bảo toàn.

### 2. Mở rộng Scan API
Đã tích hợp 4 loại scan mới:
- `ip`: Passive scan xác định thông tin Geolocation (quốc gia, thành phố, tọa độ) và ASN của IP.
- `port`: Active TCP Connect scan sử dụng worker pool tối ưu và banner grabbing để bắt thông tin phiên bản dịch vụ. Có validation giới hạn chỉ quét loopback IP (`127.0.0.1`, `::1`, `localhost`) để đảm bảo an toàn.
- `ssl`: Active TLS handshake quét cấu hình SSL/TLS (Phiên bản TLS, Cipher suite, Key exchange, Subject, Issuer, Expiry status, SANs, Grade và Issues).
- `tech`: Active HTTP scanner phát hiện header và meta tags để nhận diện các framework/thư viện sử dụng (Nginx, React, Express, v.v.).

### 3. Unit Tests
Chạy thành công suite unit test:
```bash
go test ./...
```
Output:
```
ok      mini-asm/internal/model
ok      mini-asm/internal/scanner
ok      mini-asm/internal/service
ok      mini-asm/internal/validator
```

### 4. Giao diện Frontend (React)
- **Scanning Operations**: Thêm các nút chọn và warnings đầy đủ đối với active scans (Port, SSL, Tech).
- **Dashboard**: Tích hợp hiển thị thống kê tổng quan (Assets count by type, status).
- **Scan Results**: Thiết kế visualizers chi tiết hiển thị:
  - Bản đồ tọa độ, thông tin quốc gia, ASN cho Geolocation scan.
  - Bảng cổng mở kèm thông tin dịch vụ và banner grabbing cho Port scan.
  - Bảng bảo mật chứng chỉ, SSL grade, cipher suite và các lỗi bảo mật cho SSL/TLS scan.
  - Danh sách các công nghệ (Web Server, JS Library) và HTTP response headers nhận diện được cho Tech scan.
