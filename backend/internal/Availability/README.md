# Availability

**Truy vết:** FR-06; WBS 1.3.2.3.

Read availability theo court/date: loại inactive court, ngoài giờ, past, blackout và slot đang bị active booking chiếm. Dùng read data/contract; không gọi Booking Eligibility để tính availability, tránh vòng phụ thuộc.

NFR-08. Mỗi khung giờ có `status` và cờ `available`. Thứ tự ưu tiên là `past` (đã bắt đầu), `blackout` (bảo trì), `booked` (đã xác nhận hoặc đang giữ chỗ chờ thanh toán), rồi `available`. Chỉ trạng thái cuối có cờ khả dụng. API không trả thông tin người đặt hay nội dung bảo trì.
