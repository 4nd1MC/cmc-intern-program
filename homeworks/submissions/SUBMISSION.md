# Homework Submission - Day 3

**Họ tên:** Phan Anh Duy
**Repository:** [cmc-intern-program](https://github.com/4nd1MC/cmc-intern-program)

---

## 📑 Các bài đã hoàn thành

- [x] **Bài 1: Migrate sang Database (30 điểm)**
  - Chuyển đổi hoàn toàn từ in-memory sang PostgreSQL database.
  - Tự động áp dụng migrations khi khởi động Go server.
- [x] **Bài 2: Mở rộng Scan API (25 điểm + Bonus 15 điểm)**
  - Tích hợp thêm các scanner mới: IP Geolocation/ASN, TCP connect Port scan (có worker pool và banner grab), SSL/TLS scan, và Technology detection.
  - Lưu trữ kết quả dạng cấu trúc JSONB trong bảng `scan_results`.
  - Kiểm tra điều kiện bảo mật (chỉ cho phép quét loopback IP `127.0.0.1` với cổng quét hoạt động).
- [x] **Bài 3: Viết Unit Tests (20 điểm)**
  - Viết unit test cho Scanner (DNS, Port) và Service (AssetService sử dụng MockStorage).
- [x] **Bài 4: Tích hợp Frontend (20 điểm)**
  - Tích hợp hoàn toàn các tính năng quét mới vào dashboard React+Vite.
  - Xây dựng giao diện visualizer trực quan chi tiết cho từng loại kết quả quét.
- [x] **Bài 5: CI/CD với GitHub Actions (25 điểm - Bonus 🌟)**
  - Cấu hình pipeline tự động kiểm thử code mỗi khi push commit hoặc pull request.
- [x] **Bài 6: Deploy với Docker Compose (15 điểm - Bonus 🌟)**
  - Xây dựng tệp cấu hình `docker-compose.yml` triển khai cả stack gồm db, backend, frontend.

---

## 🛠️ Chi tiết kỹ thuật & Hướng dẫn kiểm thử

### 1. Database Migrations (Bài 1)
Hệ thống sử dụng các file script migration đặt tại `homeworks/Day3/backend/migrations/` để thiết lập bảng. Khi khởi động ứng dụng Go, hệ thống tự động quét và chạy các file migration `.up.sql`.

Dữ liệu được lưu trữ bền vững trong database PostgreSQL. Khi tắt/mở lại server, dữ liệu không bị mất.

### 2. Quét An Toàn & Bảo Mật (Bài 2)
Các active scanner được lập trình để từ chối quét các dải IP công cộng nhằm tuân thủ luật bảo mật.
* **Lớp kiểm tra an toàn (Safety Check)**:
  ```go
  func IsLoopback(ipStr string) bool {
      ip := net.ParseIP(ipStr)
      if ip == nil {
          return false
      }
      return ip.IsLoopback()
  }
  ```
* **Tính năng quét cổng (TCP Port Scanner)**: Sử dụng mô hình Worker Pool (mặc định 10 workers) để quét song song nhanh chóng, đồng thời đọc banner trả về từ socket của cổng đang mở (banner grab).

### 3. Kết quả chạy Unit Tests (Bài 3)
Chạy lệnh kiểm thử trong thư mục `backend`:
```bash
go test -v ./...
```
Output chứng minh:
```
=== RUN   TestAssetValidation
--- PASS: TestAssetValidation (0.00s)
=== RUN   TestAssetService_CreateAsset
--- PASS: TestAssetService_CreateAsset (0.00s)
=== RUN   TestDNSScanner_Scan
--- PASS: TestDNSScanner_Scan (0.04s)
=== RUN   TestPortScanner_Scan_Safety
--- PASS: TestPortScanner_Scan_Safety (0.00s)
PASS
ok      mini-asm/internal/scanner       0.065s
ok      mini-asm/internal/service       0.004s
```

### 4. Giao diện Frontend Visualizers (Bài 4)
Giao diện React được nâng cấp để hiển thị kết quả phân tích:
* **IP Geolocation**: Hiển thị vị trí thành phố, quốc gia, tọa độ vĩ độ/kinh độ, nhà cung cấp dịch vụ mạng (ISP) và mô tả mạng ASN.
* **Port Scanner**: Hiển thị cổng mở, tên dịch vụ nhận diện, và thông tin banner dịch vụ thu thập được.
* **SSL/TLS Certificate**: Đánh giá Grade bảo mật (A, B, C, F), hiển thị thông tin nhà cấp phát (Issuer), thời hạn hiệu lực, các lỗi bảo mật phát hiện (self-signed, expired).
* **Technology Stack**: Bảng liệt kê các công nghệ web phát hiện kèm độ tin cậy và danh sách HTTP Response Headers.

### 5. Cấu hình CI/CD (Bài 5)
File cấu hình tự động tại `.github/workflows/ci.yml` tự động khởi chạy môi trường trên GitHub Actions để chạy thử nghiệm unit test mỗi khi có thay đổi được đẩy lên.
Nếu có bất kỳ kiểm thử nào bị lỗi, Pull Request sẽ bị chặn merge vào nhánh chính nhờ thiết lập luật bảo vệ nhánh (`Branch Protection Rules`).

### 6. Khởi chạy với Docker Compose (Bài 6)
Để khởi chạy toàn bộ hệ thống gồm Cơ sở dữ liệu PostgreSQL, Backend API và React Frontend, chỉ cần chạy lệnh duy nhất tại thư mục dự án:
```bash
docker compose up --build -d
```
Ứng dụng sẽ hoạt động tại các địa chỉ:
* **Frontend**: `http://localhost:3000`
* **Backend API**: `http://localhost:8080`
* **Database (Postgres)**: `localhost:7432`

### Link hình ảnh 
https://plane.thangluu.org/csu-talent-2026/projects/a6d79656-dda1-4e4a-8c5b-e9a584f04f43/pages/890e7a64-b046-49cd-b204-a0f8ba3c832c/
