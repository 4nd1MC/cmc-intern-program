#External Attack Surface Management (EASM) System
Triển khai hệ thống Quản lý Bề mặt Tấn công bên ngoài (EASM).
---
## Hướng dẫn xem Bài tập về nhà (Homework)
> [!IMPORTANT]
> Nhánh `main` của kho lưu trữ này được giữ sạch sẽ (chỉ chứa giới thiệu chung). Toàn bộ mã nguồn chạy thực tế của **Day 1** và **Day 3** cùng tài liệu báo cáo kết quả đều nằm ở nhánh **`homework`**.
**[Nhấp vào đây để chuyển sang nhánh `homework` và xem mã nguồn bài làm](https://github.com/4nd1MC/cmc-intern-program/tree/homework)**
---
## Giới thiệu về Ứng dụng EASM
Hệ thống **EASM** (External Attack Surface Management) là công cụ thu thập thông tin tình báo và rà quét lỗ hổng từ bên ngoài đối với các tài sản số của tổ chức (Tên miền, IP, Subdomain). Dự án được triển khai bằng **Go (Backend)** và **React + Vite (Frontend)**, hỗ trợ lưu trữ dữ liệu bền vững trên cơ sở dữ liệu **PostgreSQL**.
### Các tính năng cốt lõi (Day 1 & Day 3):
1. **Quản lý Tài sản (Asset Management)**:
   - Thêm mới, cập nhật, liệt kê và xóa bỏ tài sản số (Tên miền, Địa chỉ IP).
   - Hỗ trợ API thống kê tổng quan số lượng tài sản theo loại và trạng thái.
   - Thao tác hàng loạt (Batch Create, Batch Delete).
2. **Quét thụ động (Passive Reconnaissance - An toàn)**:
   - **DNS Scanning**: Truy vấn các bản ghi DNS phổ biến (A, AAAA, MX, TXT, CNAME).
   - **WHOIS Lookup**: Thu thập thông tin đăng ký tên miền, ngày khởi tạo, ngày hết hạn và Nameservers.
   - **Subdomain Enumeration**: Dò quét và phát hiện các tên miền phụ thông qua cơ chế bruteforce từ từ điển (wordlist).
   - **IP Geolocation & ASN**: Xác định vị trí địa lý của địa chỉ IP, quốc gia, tọa độ, và thông tin mạng ASN.
3. **Quét chủ động (Active Probing - Cần quyền hạn)**:
   - **TCP Port Scan**: Quét các cổng dịch vụ đang mở trên mục tiêu sử dụng cơ chế Worker Pool tối ưu, đồng thời thực hiện Banner Grabbing để thu thập phiên bản phần mềm.
   - **SSL/TLS Scan**: Đánh giá cấu hình chứng chỉ TLS, cipher suite và tính toán mức độ bảo mật (Security Grade: A, B, C, F) cùng các cảnh báo cấu hình sai.
   - **Tech Stack Detection**: Phân tích HTTP Headers và HTML Meta Tags để nhận diện các công nghệ đang được sử dụng (Nginx, React, Express, v.v.).
4. **Kiểm thử tự động & Triển khai**:
   - Viết Unit Tests kiểm tra dịch vụ và thuật toán quét.
   - Pipeline **GitHub Actions** tự động chạy kiểm thử khi có cập nhật.
   - Hỗ trợ triển khai nhanh qua **Docker Compose** chỉ bằng một câu lệnh.
