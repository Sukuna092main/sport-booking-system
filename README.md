<h1 align="center">Sport Booking System</h1>

<p align="center">
  <strong>Hệ thống đặt sân thể thao</strong><br>
  Bài tập lớn học phần Quản lý dự án phần mềm · Nhóm 9 · PTIT
</p>

<p align="center">
  <a href="https://github.com/Sukuna092main/sport-booking-system/actions/workflows/ci.yml?query=branch%3Adevelop"><img alt="CI · develop" src="https://github.com/Sukuna092main/sport-booking-system/actions/workflows/ci.yml/badge.svg?branch=develop"></a>
  <a href="https://sport-booking-system-ochre.vercel.app"><img alt="Demo trên Vercel" src="https://img.shields.io/badge/Demo-Vercel-171717?logo=vercel&amp;logoColor=white"></a>
  <a href="https://sport-booking-api-staging.onrender.com/api/v1/docs"><img alt="Swagger UI · OpenAPI 3.0.3" src="https://img.shields.io/badge/OpenAPI-3.0.3-39782D?logo=swagger&amp;logoColor=white"></a><br>
  <a href="backend/go.mod"><img alt="Go 1.25" src="https://img.shields.io/badge/Go-1.25-007D9C?logo=go&amp;logoColor=white"></a>
  <a href="frontend/package.json"><img alt="React 19" src="https://img.shields.io/badge/React-19-087EA4?logo=react&amp;logoColor=white"></a>
  <a href="docker-compose.yml"><img alt="PostgreSQL 17" src="https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&amp;logoColor=white"></a>
  <a href="docker-compose.yml"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-1D63ED?logo=docker&amp;logoColor=white"></a>
</p>

<p align="center">
  <a href="https://sport-booking-system-ochre.vercel.app/courts"><strong>Xem lịch sân</strong></a> ·
  <a href="https://sport-booking-api-staging.onrender.com/api/v1/docs">Swagger UI</a> ·
  <a href="docs/README.md">Hồ sơ dự án</a> ·
  <a href="https://trello.com/b/YHI1iwU2/nhom9quanlyduanphanmem">Trello</a>
</p>

## Tổng quan

Sport Booking System là ứng dụng web đặt sân và quản lý lịch hoạt động cho Trung tâm thể thao An Phú, đơn vị sử dụng giả định trong đồ án.

Khi hai khách cùng chọn một khung giờ trống, hệ thống kiểm tra lại lịch ngay lúc lưu đơn. Nếu một khách đã giữ chỗ, yêu cầu còn lại nhận mã HTTP 409. Với đơn gồm nhiều khung giờ liên tiếp, chỉ một khung bị trùng cũng khiến toàn bộ giao dịch bị hủy. Nhờ đó, khách có thể chọn lịch khác mà không bị giữ lại một phần đơn cũ.

| Người dùng | Chức năng |
| --- | --- |
| Khách xem lịch | Tra cứu sân theo môn thể thao, xem giá và các khung giờ theo ngày. |
| Khách có tài khoản | Đặt các khung liên tiếp, thanh toán tiền cọc ở chế độ thử nghiệm, xem và hủy đơn của mình, quản lý phiên đăng nhập và mật khẩu. |
| Quản trị viên | Quản lý loại thể thao, sân, bảng giá, giờ hoạt động, lịch bảo trì và đơn đặt sân. |

**Phạm vi bàn giao** gồm 23 yêu cầu chức năng. Đổi lịch trực tiếp, hoàn tiền tự động và xử lý khách vắng mặt nằm ngoài phạm vi đợt này.

### Mục lục

[Nhóm thực hiện](#nhóm-thực-hiện) · [Quản lý dự án](#quản-lý-dự-án) · [Nghiệm thu](#nghiệm-thu-và-kiểm-thử) · [Kiến trúc](#kiến-trúc-hệ-thống) · [Cài đặt](#chạy-trên-máy-cá-nhân) · [Kiểm thử tự động](#kiểm-thử-tự-động) · [Đóng góp](#quy-trình-đóng-góp)

## Nhóm thực hiện

Học viện Công nghệ Bưu chính Viễn thông (PTIT) · Khoa Công nghệ Thông tin 2<br>
Lớp **D23CQCNPM01-N** · Giảng viên hướng dẫn **ThS. Lý Tuấn Anh**

| Thành viên | Vai trò | Công việc phụ trách |
| --- | --- | --- |
| Hoàng Phú Huy | Quản lý dự án, Backend | Phân rã công việc, theo dõi tiến độ, kiểm soát thay đổi và xử lý giao dịch đặt sân. |
| Phạm Bảo Duy | Frontend, UI/UX | Thiết kế giao diện khách hàng và quản trị, tích hợp API, đối chiếu lịch và số tiền hiển thị. |
| Võ Nguyễn Bảo Hưng | QA/QC, DevOps | Lập kịch bản kiểm thử, kiểm tra đặt sân đồng thời, triển khai môi trường thử và diễn tập khôi phục dữ liệu. |

## Quản lý dự án

Nhóm lập kế hoạch theo cấu trúc phân rã công việc (WBS) và phát triển theo Sprint. Mỗi thẻ Trello có một người chủ trì. Ba thay đổi dưới đây ảnh hưởng trực tiếp đến lịch bàn giao và phạm vi nghiệm thu.

| Ngày | Quyết định | Tác động đến kế hoạch |
| --- | --- | --- |
| 12/10/2026 · CHG-01 | Tăng từ 5 lên 7 Sprint để dành thời gian cho kiểm thử và bàn giao. | Quỹ giờ tăng 120 giờ theo kế hoạch 20 giờ/người/tuần. Mốc bàn giao nội bộ chuyển sang 20/11. |
| 18/11/2026 · CHG-02 | Bổ sung quản lý phiên đăng nhập, mật khẩu, email và đặt cọc. | Phạm vi tăng từ 19 lên 23 yêu cầu chức năng. Nhóm bổ sung UAT-11 đến UAT-13 và hoàn tất thay đổi ngày 23/11. |
| 23/11/2026 · CHG-03 | Chuyển từ VNPay sang Stripe thử nghiệm sau khi gặp trở ngại đăng ký tài khoản thử (R-13). | Nhóm giữ yêu cầu đặt cọc FR-23, kiểm tra lại giao dịch và bàn giao ngày 26/11, muộn 6 ngày so với mốc 20/11. |

### Công sức và ngân sách

| Chỉ tiêu | Căn cứ và kết quả |
| --- | --- |
| Công sức kế hoạch | 71 thẻ, 598 giờ công cho phạm vi ban đầu. Với 3 người làm 20 giờ/tuần trong 7 tuần, quỹ giờ của nhóm là 420 giờ. Nhu cầu vượt quỹ **178 giờ**. |
| Phương án 25 giờ/người/tuần | Quỹ giờ tăng lên 525 giờ. Nhu cầu vẫn vượt quỹ 73 giờ. Riêng Huy phụ trách backend có 175 giờ cho 254 giờ công dự kiến. |
| Hiệu suất theo giờ công | 5 thẻ có nhật ký ghi nhận 30 giờ thực tế trên 30 giờ dự toán. Mẫu này chiếm 5,02% tổng giờ kế hoạch và có CPI theo giờ bằng 1. |
| Ngân sách doanh nghiệp mô phỏng | 1,5 tỷ đồng, gồm đường cơ sở 1,35 tỷ đồng và dự phòng quản lý 150 triệu đồng. |
| Chi phí đồ án | 598 giờ × 50.000 đồng/giờ tương đương 29,9 triệu đồng theo đơn giá giả định. Thực chi riêng cho hạ tầng và công cụ đến 26/11/2026 là 0 đồng. |

### Hồ sơ và minh chứng

| Nội dung đối chiếu | Tài liệu | Báo cáo cuối kỳ |
| --- | --- | --- |
| Mục tiêu, phạm vi và phân công | [Đặc tả yêu cầu, WBS và kế hoạch quản lý](docs/README.md) · [Bảng công việc Trello](https://trello.com/b/YHI1iwU2/nhom9quanlyduanphanmem) | Chương 1–3 |
| Tiến độ, nguồn lực và chi phí | [Biên bản Sprint 2](docs/project-control/SPRINT2_REVIEW_RETROSPECTIVE.md) · [Đề xuất môi trường thử](docs/planning/ONLINE_ENVIRONMENT_PLAN_CHANGE.md) | Chương 4–5, Phụ lục E |
| Chất lượng và nghiệm thu | [Đặt sân đồng thời](docs/testing/QA_S3_BOOKING_CORE_REPORT.md) · [Hiệu năng](docs/testing/QA_S5_PERFORMANCE_REPORT.md) · [UAT Sprint 6](docs/uat/UAT_EXECUTION_AND_ACCEPTANCE_REPORT.md) | Chương 6, Phụ lục C |
| Rủi ro, thay đổi và phối hợp | [Tích hợp Stripe](docs/BE_FE_STRIPE_HANDOFF.md) · [Quy trình làm việc trên GitHub](docs/GITHUB_BRANCH_WORKFLOW_SPORT_BOOKING.md) | Chương 7–8, Phụ lục A |
| Bàn giao và đánh giá | [Triển khai bản RC](docs/operations/FINAL_DEPLOYMENT_REPORT.md) · [Sao lưu và khôi phục](docs/operations/BACKUP_RESTORE_READINESS_REPORT.md) | Chương 9, Phụ lục B và D |

Báo cáo cuối kỳ nằm trong hồ sơ nộp học phần. Quyền truy cập Google Docs và Trello do nhóm quản lý.

## Nghiệm thu và kiểm thử

Ngày **26/11/2026**, đại diện An Phú trong tình huống mô phỏng xác nhận nghiệm thu [bản `798ce4c`](https://github.com/Sukuna092main/sport-booking-system/commit/798ce4c10a9441912b5f76ffddd264841df03daf). Phiếu nghiệm thu ghi nhận ba lỗi nhẹ. Qua hai đợt kiểm thử, nhóm ghi nhận **13/13 kịch bản UAT đạt yêu cầu**.

| Đợt | Phạm vi | Minh chứng |
| --- | --- | --- |
| 17/11 · Goose v11 | UAT-01 đến UAT-10, gồm 20 yêu cầu API và 38 phép kiểm. | [Bộ Postman](postman/Sport-Booking-UAT-Sprint6.postman_collection.json) · [Báo cáo thực thi](docs/uat/UAT_EXECUTION_AND_ACCEPTANCE_REPORT.md) |
| 25–26/11 · Goose v15 | UAT-11 đến UAT-13 cho phiên đăng nhập, mật khẩu, email và đặt cọc. | Phiếu UAT-SB-001 v2.0 · Bảng 6.3 và Phụ lục C của báo cáo cuối kỳ |

### Kiểm tra sau nghiệm thu

Ngày 24/12, nhóm kiểm tra lại cách làm tròn tiền cọc và thời hạn hiển thị trên [bản sửa giao diện](https://github.com/Sukuna092main/sport-booking-system/pull/59). Ngày 26/12, nhóm kiểm tra thêm ba tiêu chí sau (mục 6.3–6.6 của báo cáo cuối kỳ).

| Tiêu chí | Kết quả | Đánh giá |
| --- | --- | --- |
| Chống đặt trùng (FR-11, NFR-05) | Trong 10 yêu cầu đồng thời, một đơn giữ đủ hai khung liên tiếp. Chín yêu cầu còn lại nhận HTTP 409. | Đạt trong kịch bản đã thử. |
| Thời gian tra cứu (NFR-07) | Sau 5 khoảng nghỉ, 6/11 lượt trả đủ dữ liệu trong 2 giây (54,55%). Cả 5 lượt đầu đều không đạt, gồm 3 lượt chậm và 2 phản hồi HTTP 429. | Thấp hơn ngưỡng 95%. Nhóm tiếp tục theo dõi R-04 và đo riêng lượt đầu. |
| Phân biệt trạng thái sân (NFR-08) | Trên máy cục bộ, giao diện phân biệt giờ đã đặt và giờ bảo trì. Trên staging, 228 khung được kiểm tra gồm 150 khung trống và 78 khung đã qua. | Kết luận về hai nhãn hiển thị áp dụng cho bản cục bộ. [Bộ kiểm thử NFR-08](postman/NFR08.md). |

Sau khi đối chiếu phiếu nghiệm thu, nhóm ghi nhận 11 trong 14 rủi ro đã đóng. Ba rủi ro tiếp tục theo dõi gồm tốc độ phản hồi sau thời gian nghỉ (R-04), phạm vi truy cập gói triển khai có tệp cấu hình (R-10) và thời điểm gửi thư nhắc lịch (R-14).

## Kiến trúc hệ thống

Trên staging, Vercel phục vụ giao diện React. Trình duyệt gọi API Go/Gin trên Render, còn Neon lưu dữ liệu PostgreSQL. Khi chạy cục bộ, Docker Compose khởi động API và tiến trình nền từ cùng một bản dựng backend.

```mermaid
flowchart LR
    Web["Trình duyệt<br/>React và TypeScript"] -->|REST API| API["Go và Gin"]
    API --> DB[("PostgreSQL 17")]
    API -->|Tạo phiên thanh toán| Stripe["Stripe Checkout<br/>Chế độ thử nghiệm"]
    Stripe -->|Webhook| API
    Worker["Tiến trình nền"] -->|Xử lý đơn hết hạn và thư chờ gửi| DB
    Worker -->|Gửi thư| SMTP["SMTP"]
```

### Trạng thái khung giờ

[API lịch sân](backend/internal/Availability/rules.go) xét các trạng thái theo thứ tự từ trên xuống. Chỉ khung giờ có `available=true` mới cho phép khách chọn.

| Giá trị `status` | Ý nghĩa trên lịch | Có thể đặt |
| --- | --- | :---: |
| `past` | Khung giờ đã bắt đầu hoặc đã qua. | Không |
| `blackout` | Sân bị khóa theo lịch bảo trì. | Không |
| `booked` | Đơn đã xác nhận hoặc đang giữ chỗ để thanh toán. | Không |
| `available` | Khung giờ còn trống. | Có |

Khi bật Stripe thử nghiệm, [dịch vụ đặt sân](backend/internal/Booking/repository.go) tạo đơn `PENDING_PAYMENT` và giữ sân trong 35 phút. Tiền cọc bằng 30% giá trị đơn. Khi nhận được webhook hợp lệ cho giao dịch đúng hạn, hệ thống chuyển đơn sang `CONFIRMED`. Khi hết hạn, hệ thống trả lại khung giờ. Khoản thanh toán đến muộn được đánh dấu `PAID_REVIEW` để đối soát. Đơn đã hết hạn không chiếm lại sân.

### Cấu trúc mã nguồn

| Đường dẫn | Nội dung |
| --- | --- |
| [backend/cmd](backend/cmd) · [backend/internal](backend/internal) | API, tiến trình nền và các phân hệ nghiệp vụ. |
| [backend/migrations](backend/migrations) | 15 bản cập nhật lược đồ PostgreSQL do Goose quản lý. |
| [frontend/src](frontend/src) | Giao diện React, TypeScript, Vite và các [tuyến truy cập](frontend/src/app/router/AppRouter.tsx) theo vai trò. |
| [docs](docs) · [postman](postman) | Hồ sơ kỹ thuật, báo cáo kiểm thử và các bộ yêu cầu API. |
| [scripts/dev](scripts/dev) · [.github/workflows](.github/workflows) | Khởi tạo môi trường, đo hiệu năng, diễn tập khôi phục và kiểm tra tự động. |

## Chạy trên máy cá nhân

Môi trường cục bộ dùng Git, PowerShell và Docker Desktop ở chế độ Linux containers. [Docker Compose](docker-compose.yml) sử dụng cổng `5432` cho PostgreSQL, `8080` cho API và `5173` cho giao diện. Go và Node.js chạy trong quá trình dựng container.

### 1. Cài đặt và khởi động

Từ một thư mục trống, chạy các lệnh sau trong PowerShell. Với bản sao có sẵn, thư mục làm việc là nơi chứa `docker-compose.yml`.

```powershell
git clone --branch develop https://github.com/Sukuna092main/sport-booking-system.git
Set-Location sport-booking-system
.\scripts\dev\Initialize-LocalEnv.ps1
docker compose config --quiet
docker compose up --build -d
docker compose ps -a
```

[Script khởi tạo](scripts/dev/Initialize-LocalEnv.ps1) tạo `.env` từ [cấu hình mẫu](.env.example), sinh mật khẩu PostgreSQL và các khóa ngẫu nhiên. Script dừng nếu `.env` đã tồn tại. Tệp này chỉ lưu trên máy cá nhân.

| Thành phần | Kết quả khi khởi động thành công |
| --- | --- |
| PostgreSQL và Goose | Dịch vụ `db` ở trạng thái `healthy`. Dịch vụ `migrate` kết thúc với mã 0. |
| API | [GET /api/v1/ping](http://localhost:8080/api/v1/ping) trả HTTP 200. [Swagger UI](http://localhost:8080/api/v1/docs) hiển thị [đặc tả OpenAPI](backend/internal/platform/openapi/openapi.yaml). |
| Giao diện | [Trang chủ](http://localhost:5173) hiển thị và mở được danh sách sân. |

### 2. Tạo dữ liệu và thử đặt sân

Cơ sở dữ liệu mới chỉ có cấu trúc bảng. Kịch bản dưới đây dùng hai tài khoản và một sân thử trên máy cá nhân.

1. [Đăng ký](http://localhost:5173/register) hai tài khoản riêng cho quản trị viên và khách đặt sân.
2. Trong cơ sở dữ liệu **cục bộ** dùng cấu hình mặc định, thay `admin@example.com` bằng email tài khoản quản trị vừa đăng ký rồi chạy lệnh dưới đây. Kết quả `UPDATE 1` xác nhận một tài khoản được cập nhật.

   ```powershell
   docker compose exec db psql -U sport -d sport_booking -c "UPDATE users SET role='ADMIN' WHERE email='admin@example.com';"
   ```

3. Đăng nhập lại bằng tài khoản quản trị. Tạo [loại thể thao](http://localhost:5173/admin/sport-types), thêm [sân](http://localhost:5173/admin/courts) và lưu [giờ hoạt động](http://localhost:5173/admin/schedule) cho ngày muốn thử.
4. Dùng tài khoản khách để [chọn sân](http://localhost:5173/courts), đặt một khung giờ trong tương lai rồi kiểm tra [danh sách đơn](http://localhost:5173/bookings). Khi hủy đơn hợp lệ, khung giờ đó sẽ trống trở lại.

### 3. Cấu hình thanh toán và email

| Chức năng | Cấu hình mặc định | Cấu hình thử nghiệm |
| --- | --- | --- |
| Đặt cọc | `PAYMENT_ENABLED=false`, đơn hợp lệ được xác nhận ngay. | `PAYMENT_ENABLED=true`, khóa thử `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET` và giá thanh toán của sân. Stripe chuyển tiếp sự kiện đến `/api/v1/payments/stripe/webhook`. |
| Gửi thư | `EMAIL_ENABLED=false` và `EMAIL_WORKER_ENABLED=false`. | Cả hai cờ đặt thành `true`. API và worker dùng chung `EMAIL_ENCRYPTION_KEY`. Tài khoản SMTP và địa chỉ gửi thư được khai báo trong `.env`. |

Lệnh `docker compose up -d` áp dụng các thay đổi cấu hình dịch vụ. [Tài liệu tích hợp Stripe](docs/BE_FE_STRIPE_HANDOFF.md) mô tả các yêu cầu API và trạng thái giao dịch.

<details>
<summary>Xử lý sự cố và dừng dịch vụ</summary>

| Hiện tượng | Cách kiểm tra |
| --- | --- |
| Compose báo biến môi trường rỗng | Đối chiếu `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` và `JWT_SECRET` trong `.env` với cấu hình mẫu. |
| Giao diện không tải được dữ liệu | Kiểm tra `docker compose ps -a` và `docker compose logs --tail 50 db migrate backend`. |
| Danh sách sân trống | Kiểm tra sân đang hoạt động và lịch mở cửa của ngày được chọn. |
| Đơn được xác nhận ngay | Kiểm tra `PAYMENT_ENABLED`. Đây là hành vi mặc định khi tắt thanh toán. |

Lệnh `docker compose stop` dừng các dịch vụ và giữ dữ liệu trong Docker volume.

</details>

## Kiểm thử tự động

[GitHub Actions](.github/workflows/ci.yml) chạy khi có pull request vào `main` hoặc `develop` và khi có mã mới trên `develop`. CI kiểm tra cả chiều nâng cấp và hoàn tác migration, chạy `go test -race` cho backend, đồng thời kiểm tra mã nguồn, kiểu dữ liệu, chạy Vitest và dựng frontend trong một job riêng.

| Phạm vi | Cách kiểm tra |
| --- | --- |
| Backend | Go 1.25, PostgreSQL 17 và cơ sở dữ liệu độc lập có tên kết thúc bằng `_test`. |
| Frontend | Node.js 22, npm, ESLint, Vitest và bản dựng Vite. |
| Kiểm thử API | [Postman UAT Sprint 6](postman/Sport-Booking-UAT-Sprint6.postman_collection.json) và [hướng dẫn chạy Newman cho NFR-08](postman/NFR08.md). Bộ NFR-08 chạy riêng với dữ liệu thử cục bộ. |
| Hiệu năng | [Đo thời gian tra cứu](scripts/dev/Measure-ReadLatency.ps1) theo NFR-07. Kết quả tách lượt đầu sau thời gian nghỉ và các lượt tiếp theo. |

<details>
<summary>Chạy kiểm thử backend trên máy cá nhân</summary>

Các lệnh chạy từ thư mục gốc, với Go 1.25 trên máy và dịch vụ `db` dùng cấu hình mặc định. Lệnh tạo cơ sở dữ liệu chỉ chạy một lần.

```powershell
docker compose exec db createdb -U sport sport_booking_test
```

[Thư viện testdb](backend/internal/platform/testdb/testdb.go) bỏ qua các phép thử tích hợp khi không có `TEST_DATABASE_URL`. Đoạn lệnh sau tạo chuỗi kết nối trong phiên PowerShell hiện tại.

```powershell
$dbPassword = docker compose exec -T db printenv POSTGRES_PASSWORD
$env:TEST_DATABASE_URL = "postgresql://sport:${dbPassword}@localhost:5432/sport_booking_test?sslmode=disable"
Push-Location backend
go vet ./...
go test -count=1 ./...
go build ./...
Pop-Location
Remove-Item Env:TEST_DATABASE_URL
Remove-Variable dbPassword
```

</details>

<details>
<summary>Chạy kiểm thử frontend trên máy cá nhân</summary>

Từ thư mục gốc, dùng Node.js 22 và npm.

```powershell
Push-Location frontend
$env:VITE_API_BASE_URL = "http://localhost:8080/api/v1"
npm ci
npm run lint
npm test
npm run build
Pop-Location
```

</details>

## Quy trình đóng góp

Nhóm tạo nhánh công việc từ `develop`, liên kết thẻ Trello với pull request và ghi lại kết quả kiểm thử. Thành viên phụ trách rà soát thay đổi trước khi hợp nhất. [Quy ước Git của nhóm](docs/GITHUB_BRANCH_WORKFLOW_SPORT_BOOKING.md) mô tả cách đặt tên nhánh, viết commit và xử lý xung đột.

[GitHub Issues](https://github.com/Sukuna092main/sport-booking-system/issues) là nơi ghi nhận lỗi. Mỗi báo cáo gồm phiên bản, môi trường, các bước tái hiện, kết quả mong đợi và kết quả thực tế. Thông tin đăng nhập được loại khỏi ảnh và nhật ký trước khi đính kèm.
