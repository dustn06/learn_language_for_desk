# Lingua Desk

**Lingua Desk** là ứng dụng học ngoại ngữ với Go làm lõi nghiệp vụ, Rust và Python hỗ trợ kiểm tra/biên soạn dữ liệu. Bản hiện tại có giao diện web desktop-style và đang hướng tới cửa sổ desktop native. Tính năng AI trong nhánh này là gia sư hội thoại: giải thích từ vựng, ngữ pháp, câu trả lời và gợi ý cách luyện tập.

## Trợ lý AI

Nhấn nút **Hỏi trợ lý AI** ở góc dưới giao diện. Trợ lý trả lời chủ yếu bằng tiếng Việt, nhận mã ngôn ngữ đang chọn làm ngữ cảnh và có thể tiếp tục hội thoại trong cửa sổ hiện tại. Lịch sử hội thoại chỉ tồn tại trong phiên trình duyệt; ứng dụng không lưu cuộc trò chuyện vào tiến trình học.

### Cấu hình

Trợ lý dùng API tương thích với định dạng OpenAI Chat Completions. Đặt khóa API ở môi trường máy chủ — **không** ghi khóa vào JavaScript, HTML, README, repository hay commit:

```bash
export AI_API_KEY="your-api-key"
# Tùy chọn; mặc định dùng gpt-4o-mini
export AI_MODEL="gpt-4o-mini"
# Tùy chọn; cần là endpoint Chat Completions tương thích
export AI_API_URL="https://api.openai.com/v1/chat/completions"
go run .
```

Windows PowerShell:

```powershell
$env:AI_API_KEY = "your-api-key"
$env:AI_MODEL = "gpt-4o-mini"
go run .
```

Kiểm tra cấu hình qua `GET /api/assistant/status`; gửi hội thoại tới `POST /api/assistant/chat`. Không có khóa thì ứng dụng vẫn chạy bình thường, còn trợ lý hiển thị hướng dẫn cấu hình. API giới hạn tối đa 12 tin nhắn gần nhất, 3.000 ký tự/tin nhắn và thời gian chờ upstream.

Dùng API AI có thể phát sinh chi phí và gửi nội dung người dùng tới nhà cung cấp. Hãy đọc điều khoản, chính sách lưu trữ dữ liệu và cấu hình hạn mức của nhà cung cấp trước khi sử dụng. Không gửi mật khẩu, khóa API hay thông tin nhạy cảm vào chat.

## Chạy ứng dụng

Yêu cầu Go 1.22 trở lên:

```bash
go test ./...
go run .
```

Mở http://localhost:8080. Máy chủ chỉ lắng nghe `127.0.0.1`. Có thể cấu hình `PORT`, `LINGUA_DATA_DIR` và `LESSONS_FILE` bằng biến môi trường.

## API chính

- `GET /api/health` — trạng thái máy chủ.
- `GET /api/languages` — danh mục ngôn ngữ mẫu.
- `GET /api/lessons?language=en` — danh sách bài học theo ngôn ngữ.
- `GET /api/lessons/{id}?language=en` — chi tiết bài học.
- `GET /api/progress?language=en` và `PUT /api/progress` — đọc/lưu tiến độ.
- `GET /api/assistant/status` — trạng thái cấu hình AI.
- `POST /api/assistant/chat` — gửi tin nhắn gia sư.

## Công cụ học liệu

Python chuyển CSV sang JSON:

```bash
python3 tools/import_lessons.py tools/examples/english_a1.csv data/lessons.json
```

Rust kiểm tra lesson pack:

```bash
cd tools/lessoncheck
cargo test
cargo run -- ../../data/lessons.json
```

Nạp lesson pack vào Go bằng biến `LESSONS_FILE=data/lessons.json`.

## Phạm vi và giới hạn

Nội dung bài học hiện là bộ mẫu, chủ yếu tiếng Anh. Danh mục khởi đầu không tương đương 7.200 khóa học đã hoàn tất. Ứng dụng không tự động gọi website Google Translate và không cung cấp bản dịch/giọng nói cho mọi ngôn ngữ. Mỗi ngôn ngữ cần học liệu, bản dịch, bàn phím, font và giọng đọc phù hợp.

Rust và Python là công cụ hỗ trợ có nhiệm vụ cụ thể; tỷ lệ ngôn ngữ trên GitHub phản ánh lượng mã được phân loại chứ không phải chất lượng sản phẩm. Không nên thêm mã lặp chỉ để làm biểu đồ tỷ lệ thay đổi.
