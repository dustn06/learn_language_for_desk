# Công cụ tạo và kiểm tra bài học

Bộ công cụ phụ trợ giúp soạn nội dung một lần rồi kiểm tra trước khi Go phục vụ nó.

## Python: CSV → JSON

```bash
python3 tools/import_lessons.py tools/examples/english_a1.csv data/lessons.json
```

CSV có cột `id,language,title,description,level,durationMinutes,questions`; cột `questions` là một mảng JSON để giữ nguyên dấu phẩy và Unicode. Script dùng thư viện chuẩn Python, kiểm tra schema cơ bản và xuất JSON UTF-8.

## Rust: kiểm tra gói bài học

```bash
cd tools/lessoncheck
cargo test
cargo run -- ../../data/lessons.json
```

Validator Rust dùng `serde`/`serde_json`, kiểm tra ID trùng, dạng câu hỏi, đáp án và số lựa chọn. Go tiếp tục kiểm tra ngôn ngữ có trong catalog của ứng dụng.

## Nạp gói vào ứng dụng Go

```bash
LESSONS_FILE=data/lessons.json go run .
```

Go kiểm tra gói khi khởi động và trả nội dung qua `GET /api/lessons?language=en` hoặc `GET /api/lessons/english-greetings?language=en`. Nếu không đặt `LESSONS_FILE`, ứng dụng dùng bài học mẫu tích hợp.
