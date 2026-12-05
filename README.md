# Lingua Desk

Ứng dụng học ngoại ngữ chạy cục bộ trên máy tính, xây dựng bằng Go và giao diện HTML/CSS/JavaScript. Bài tập mẫu gồm trắc nghiệm từ vựng, điền từ, luyện viết và nghe; lựa chọn bằng chuột hoặc phím A/B/C/D. Câu sai được đưa trở lại sau vài câu, còn tiến trình được lưu trong trình duyệt.

## Chạy ứng dụng

Yêu cầu Go 1.22 trở lên. Tại thư mục dự án, chạy:

```bash
go run .
```

Mở http://localhost:8080. Có thể đặt cổng khác bằng biến môi trường `PORT`.

## Tính năng hiện có

- Trang tổng quan chào buổi sáng/chiều/tối theo giờ địa phương, lời nhắc luân phiên và tiến độ học.
- Chọn ngôn ngữ từ danh mục khởi đầu; nội dung bài học hiện là bộ câu hỏi minh họa tiếng Anh.
- Bốn dạng bài: chọn nghĩa, điền chỗ trống, nghe và chọn đáp án, viết câu theo gợi ý.
- Phím A/B/C/D để chọn nhanh; nhấn Enter để kiểm tra câu viết.
- Câu sai được lặp lại sau các câu khác; dùng Speech Synthesis của trình duyệt để đọc từ/câu mẫu.
- Lưu tiến độ và lựa chọn ngôn ngữ bằng localStorage trên thiết bị.
- Giao diện responsive, phong cách bảng hỏi học tập, có trang chủ, bài học, ôn tập và thư viện từ.

## Phạm vi ngôn ngữ và Google Dịch

Google Dịch không hỗ trợ toàn bộ khoảng 7.200 ngôn ngữ đang được sử dụng trên thế giới. Danh mục trong bản khởi đầu là một số ngôn ngữ phổ biến, không phải cam kết hỗ trợ đầy đủ mọi ngôn ngữ. Nội dung học mẫu hiện chỉ có tiếng Anh; muốn có bài học cho ngôn ngữ khác cần bổ sung bản dịch, câu hỏi và giọng đọc phù hợp. Ứng dụng chưa gọi API Google Dịch và không tải tệp âm thanh từ Google; phát âm hiện dùng giọng có sẵn của hệ điều hành/trình duyệt.

## Cấu trúc

- `main.go`: máy chủ HTTP Go, API danh mục ngôn ngữ và nhúng giao diện.
- `web/`: ứng dụng giao diện và logic bài học.

Rust/Python chưa cần thiết cho bản MVP này; có thể bổ sung như các công cụ phụ trợ độc lập khi có nhu cầu xử lý dữ liệu bài học hoặc tạo gói cài đặt.
