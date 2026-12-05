# Lingua Desk

Ứng dụng học ngoại ngữ chạy cục bộ với Go làm máy chủ và nghiệp vụ, HTML/CSS/JavaScript làm giao diện, Python hỗ trợ biên soạn dữ liệu và Rust kiểm tra gói bài học.

## Chạy ứng dụng

Yêu cầu Go 1.22 trở lên:

```bash
go test ./...
go run .
```

Mở http://localhost:8080. Máy chủ chỉ lắng nghe `127.0.0.1`. Cấu hình `PORT`, `LINGUA_DATA_DIR` và tùy chọn `LESSONS_FILE` bằng biến môi trường.

## Các phần việc theo ngôn ngữ

- **Go**: HTTP server, API, danh mục và kiểm tra bài học, lưu tiến độ JSON an toàn khi đồng thời, xác thực dữ liệu, kiểm thử backend. API: `GET /api/health`, `/api/languages`, `/api/lessons?language=en`, `/api/lessons/{id}?language=en`, `/api/progress?language=en`, `PUT /api/progress`.
- **Rust**: `tools/lessoncheck` là chương trình CLI thực tế để kiểm tra cấu trúc gói bài học và có unit tests.
- **Python**: `tools/import_lessons.py` chuyển CSV Unicode sang JSON mà Go nạp trực tiếp.
- **HTML/CSS/JavaScript**: giao diện và tương tác phía trình duyệt.

Xem hướng dẫn công cụ tại [`tools/README.md`](tools/README.md).

## Hỗ trợ ngôn ngữ và giới hạn hiện tại

Danh sách ngôn ngữ và bài học mẫu là khởi đầu, không phải 7.200 khóa học đã hoàn tất. Google Dịch không hỗ trợ tất cả ngôn ngữ đang được sử dụng; ứng dụng hiện không gọi Google Translate API, và giọng đọc mẫu dùng Speech Synthesis của trình duyệt. Mỗi ngôn ngữ cần nội dung, bản dịch và âm thanh phù hợp. Python/Rust hỗ trợ quy trình dữ liệu, không tự tạo bản dịch đúng hay ghi âm.

## Vì sao HTML vẫn chiếm tỷ lệ lớn

GitHub Linguist đếm nội dung được phân loại, không đo vai trò hay độ quan trọng. Giao diện hiện có tệp HTML và mã CSS/JavaScript nhúng/đi kèm, trong khi backend ban đầu nhỏ nên biểu đồ trước đây hiện HTML 87,2% và Go 12,8%. Bản cập nhật bổ sung quy trình biên soạn/kiểm tra bài học thực tế bằng Python/Rust và mở rộng Go để nạp, xác thực, lọc gói bài học. Tỷ lệ phần trăm chỉ thay đổi sau khi GitHub cập nhật phân tích; không nên thêm mã giả hoặc phình mã lặp chỉ để tác động biểu đồ.
