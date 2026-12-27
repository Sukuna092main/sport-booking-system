# Kiểm tra trạng thái sân bằng Postman và Newman

Bộ [Sport-Booking-NFR08](Sport-Booking-NFR08.postman_collection.json) kiểm tra phần API phục vụ NFR-08. Dùng định dạng Postman Collection v2.1, cùng định dạng với bộ UAT Sprint 6. Chạy toàn bộ theo thứ tự, một vòng trên mỗi cơ sở dữ liệu thử mới. Không chạy trên staging.

## Chạy tự động

Chuẩn bị Go theo `backend/go.mod`, PostgreSQL cục bộ có cơ sở dữ liệu tên kết thúc bằng `_test`, Node.js và Newman 6.2.3. Biến `TEST_DATABASE_URL` phải trỏ tới cơ sở dữ liệu thử. Công cụ testdb tạo lược đồ riêng, áp dụng migration và dọn lược đồ sau khi chạy. Tài khoản thử cần quyền tạo schema và các extension của dự án.

Từ thư mục gốc, với Newman trong PATH, chạy bằng PowerShell.

```powershell
Set-Location backend
go test -count=1 -tags postman -v -run '^TestPostmanAvailability$' ./internal/bootstrap
```

Nếu Windows chỉ có lệnh newman.cmd, đặt biến sau trong PowerShell trước khi chạy Go với Newman cài toàn cục qua npm.

```powershell
$env:NEWMAN_JS = Join-Path (npm.cmd root -g) 'newman/bin/newman.js'
```

Go khởi động API HTTP trên cổng ngẫu nhiên của 127.0.0.1 rồi truyền địa chỉ sang Newman. Đọc kết quả trong terminal và `output/postman/NFR08.xml` ở gốc dự án. Có thể đổi thư mục báo cáo bằng biến `SBS_POSTMAN_OUTPUT` với đường dẫn tuyệt đối. Newman trả mã khác 0 sẽ làm kiểm thử Go thất bại. Lệnh Go thông thường không bật thẻ `postman` nên CI hiện tại không tự chạy bộ này.

## Chạy trong Postman Desktop

1. Import tệp JSON và mở Collection Runner. Chọn chạy một vòng theo thứ tự mặc định.
2. Trong thư mục backend, dùng cùng cơ sở dữ liệu thử và chạy lệnh sau.

```powershell
$env:SBS_POSTMAN_DESKTOP = '1'
try {
    go test -count=1 -tags postman -v -run '^TestPostmanAvailability$' ./internal/bootstrap
} finally {
    Remove-Item Env:SBS_POSTMAN_DESKTOP
}
```

3. Sao chép địa chỉ `http://127.0.0.1:<cổng>` mà Go in vào biến `nfrOrigin` của collection, không thêm dấu / cuối. Chạy cả collection trong 5 phút. Mật khẩu thử và token chỉ dùng trong lần chạy.
4. Lưu kết quả từ Runner. Sau 5 phút, máy chủ tự đóng và Go ghi SKIP cho phiên thủ công. Căn cứ đánh giá là kết quả trên Postman Desktop. Muốn chạy lại, khởi động phiên mới để có dữ liệu sạch.

## Đọc kết quả

| Yêu cầu | Điều cần xác minh |
|---|---|
| 01 | Thứ Sáu 09/10/2026 lúc 07:30 giờ Việt Nam. Sáu khung lần lượt có trạng thái past, blackout, booked, booked, booked và available. Chỉ khung cuối có available bằng true. |
| 02–05 | Khách thử đăng ký và đăng nhập. Đặt giờ bị bảo trì hoặc đã có đơn phải nhận HTTP 409 và mã slot_unavailable. |
| 06–10 | Đặt hai khung 08–10 giờ ngày 10/10. Khi chờ cọc, cả hai hiển thị booked. Hủy đơn xong, đúng hai mã khung đó trở về available. |
| 11–16 | Đặt lại hai khung. Phút 34 chưa hết hạn. Phút 35 một đơn chuyển thành EXPIRED và cả hai khung được trả lại. |

Có 16 yêu cầu gồm 14 yêu cầu API nghiệp vụ và 2 yêu cầu điều khiển thời gian tại bước 12 và 14. Hai đường dẫn `/__test/minute/34` và `/__test/minute/35` chỉ tồn tại trong máy chủ kiểm thử của tệp [availability_postman_test.go](../backend/internal/bootstrap/availability_postman_test.go). Mỗi bước gọi hàm ExpireHolds mà tiến trình nền sử dụng. Không sửa trạng thái đơn bằng SQL.

Đây là phép thử với đồng hồ điều khiển được và PostgreSQL thật. Không đo độ trễ của tiến trình nền trên staging, không thực hiện giao dịch Stripe hay gửi email. Để đánh giá khả năng phân biệt trạng thái bằng mắt, vẫn cần minh chứng giao diện. Giữ kết quả tách biệt với đợt UAT đã nghiệm thu.
