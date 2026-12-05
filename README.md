# Lingua Desk

Ứng dụng học ngoại ngữ chạy cục bộ trên máy tính, xây dựng với **Go làm máy chủ và lớp nghiệp vụ**, HTML/CSS/JavaScript làm giao diện trình duyệt.

## Chạy ứng dụng

Yêu cầu Go 1.22 trở lên:

```bash
go run .
```

Mở http://localhost:8080. Máy chủ chỉ lắng nghe trên `127.0.0.1` để không tự mở dịch vụ ra mạng nội bộ. Đặt cổng bằng biến môi trường `PORT`; đặt vị trí dữ liệu bằng `LINGUA_DATA_DIR`.

Chạy kiểm thử:

```bash
go test ./...
```

## API Go

- `GET /api/health` — kiểm tra máy chủ.
- `GET /api/languages` — danh mục ngôn ngữ mẫu.
- `GET /api/lessons?language=en` — danh sách bài học.
- `GET /api/lessons/demo?language=en` — bài học mẫu với câu hỏi.
- `GET /api/progress?language=en` — đọc tiến độ đã lưu.
- `PUT /api/progress` — cập nhật tiến độ bằng JSON, ví dụ:

```json
{
  "language": "en",
  "completedLessons": 3,
  "correctAnswers": 12,
  "studyMinutes": 25,
  "streakDays": 4
}
```

Tiến trình API được ghi nguyên tử vào `data/progress.json`, có phân vùng theo ngôn ngữ và an toàn khi nhiều request đồng thời. API kiểm tra mã ngôn ngữ, giới hạn kích thước request và từ chối giá trị tiến độ âm. Các kiểm thử Go kiểm tra cấu trúc bài học, lưu/đọc tiến trình và xử lý mã bài học không hợp lệ.

## Tính năng giao diện hiện có

- Chào buổi sáng/chiều/tối theo giờ địa phương, lời nhắc đổi luân phiên và tiến độ.
- Bốn dạng bài mẫu: trắc nghiệm từ vựng, điền từ, nghe rồi chọn đáp án, luyện viết.
- Dùng phím A/B/C/D để chọn nhanh; câu sai được đưa lại vào lượt học.
- Phát âm qua Speech Synthesis có sẵn trong trình duyệt; tiến trình giao diện được lưu bằng localStorage.
- Trang chủ, bài học, ôn tập, thư viện từ; bố cục co giãn theo kích thước màn hình.

## Về tỷ lệ ngôn ngữ trên GitHub

Tỷ lệ ngôn ngữ là phép đo lượng nội dung mã nguồn theo từng ngôn ngữ mà GitHub Linguist nhận diện, không đo độ quan trọng hay độ phức tạp. Bản đầu có máy chủ Go rất nhỏ, còn trang giao diện chứa phần lớn nội dung nên tỷ lệ HTML cao — điều đó chưa đáp ứng mong muốn “Go là ngôn ngữ chính”. Bản cập nhật bổ sung API và nghiệp vụ Go có cấu trúc, lưu tiến trình, xác thực dữ liệu, xử lý lỗi và kiểm thử.

Tỷ lệ phần trăm vẫn phụ thuộc kích thước các tệp được GitHub phân loại; không nên tăng Go bằng mã lặp chỉ để làm đẹp biểu đồ. CSS và JavaScript cũng là thành phần giao diện riêng, không phải mã Go.

## Phạm vi hỗ trợ ngôn ngữ

Danh sách hiện tại chỉ là danh mục khởi đầu; nội dung bài học mẫu hiện là tiếng Anh. Google Dịch không hỗ trợ toàn bộ khoảng 7.200 ngôn ngữ trên thế giới. Ứng dụng chưa gọi API Google Translate và chưa có bộ bài học/âm thanh thực cho hàng nghìn ngôn ngữ. Muốn hỗ trợ thêm cần dữ liệu dịch, bài học và giọng đọc cho từng ngôn ngữ; API dịch của Google cần cấu hình sản phẩm và khóa truy cập riêng.

## Cấu trúc

- `main.go`: khởi động máy chủ, định tuyến API và nhúng giao diện.
- `api.go`: handler JSON, kiểm tra đầu vào và phản hồi lỗi.
- `catalog.go`: danh mục ngôn ngữ.
- `learning.go`: mô hình bài học, câu hỏi và lịch ôn tập.
- `progress.go`: lưu tiến trình JSON an toàn khi đồng thời.
- `api_test.go`: kiểm thử nghiệp vụ/backend.
- `web/`: giao diện desktop-style và tương tác bài học.
