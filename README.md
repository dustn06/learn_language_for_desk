# Lingua Desk

**Lingua Desk** là một ứng dụng học ngoại ngữ dành cho máy tính, được xây dựng với hướng tiếp cận **Go làm lõi xử lý**, Rust và Python làm công cụ hỗ trợ, và HTML/CSS/JavaScript làm giao diện mẫu trong giai đoạn phát triển. Dự án hướng tới một không gian học tập gọn gàng, nhất quán và tập trung vào thói quen hằng ngày: người dùng có thể chọn ngôn ngữ, làm bài trắc nghiệm, điền từ, luyện viết, nghe phát âm, ôn lại câu đã sai và theo dõi tiến độ trên chính thiết bị của mình.

Repository không chỉ là một trang giao diện. Mã nguồn hiện có đã được tổ chức thành máy chủ Go, API, catalog ngôn ngữ, mô hình bài học, bộ lưu tiến trình, công cụ nhập dữ liệu bằng Python và công cụ kiểm tra gói bài học bằng Rust. Mục tiêu dài hạn là biến Lingua Desk thành ứng dụng desktop native hoàn chỉnh, thay thế hoặc bổ sung cho lớp khởi chạy web hiện tại bằng cửa sổ ứng dụng máy tính.

> **Trạng thái dự án:** bản hiện tại là một prototype và desktop-export đang được phát triển. Nội dung bài học mẫu chủ yếu bằng tiếng Anh; danh mục ngôn ngữ không đồng nghĩa với việc đã dịch đầy đủ chương trình học cho tất cả ngôn ngữ.

---

## 1. Trải nghiệm người dùng mong muốn

Lingua Desk được thiết kế theo cảm giác học tập nhẹ nhàng, không phải một bảng công cụ kỹ thuật phức tạp. Trang chủ hiển thị lời chào theo khung giờ địa phương:

- **Buổi sáng:** từ 00:00 đến 11:59.
- **Buổi chiều:** từ 12:00 đến 16:59.
- **Buổi tối:** từ 17:00 đến 23:59.

Bên dưới lời chào là các thanh trạng thái luân phiên, ví dụ:

- “Hôm nay thế nào?”
- “Hôm nay bạn muốn học gì?”
- “Giờ ôn tập đến rồi”
- “Bạn đang làm rất tốt!”

Trang chủ còn hiển thị bài học đang tiếp tục, số bài đã hoàn thành, thời gian học, chuỗi ngày học, danh mục ngôn ngữ đang chọn và các ô nhắc ôn tập. Giao diện học chia rõ câu hỏi, đáp án, tiến trình và kết quả để người học không bị xao nhãng.

### Các dạng bài học dự kiến

#### Trắc nghiệm chọn nghĩa

Người học nhìn một từ hoặc cụm từ, sau đó chọn một trong bốn đáp án bằng chuột hoặc phím **A**, **B**, **C**, **D**. Khi chọn đáp án, ứng dụng chỉ rõ đáp án đúng/sai và giải thích ngắn gọn.

#### Điền từ vào chỗ trống

Người học hoàn thành câu bằng cách chọn từ còn thiếu. Dạng bài này giúp củng cố ngữ pháp, trật tự câu và cách dùng cụm từ trong ngữ cảnh.

#### Nghe hiểu

Mỗi câu nghe có một nút phát lại và bốn lựa chọn mô tả nội dung của đoạn âm thanh. Khi hỗ trợ phát âm đủ, hệ thống có thể phát giọng bằng engine đọc giọng của máy tính hoặc tệp âm thanh riêng đi kèm bài học.

#### Luyện viết

Người học đọc câu hướng dẫn bằng tiếng Việt hoặc một ngôn ngữ nguồn, sau đó gõ câu cần viết bằng bàn phím. Backend hoặc lớp kiểm tra câu trả lời sẽ đối chiếu nhiều biến thể được phép thay vì yêu cầu chỉ một đáp án duy nhất.

### Ôn tập thông minh

Câu trả lời sai không biến mất ngay mà được đưa trở lại sau một khoảng số câu ngẫu nhiên. Cơ chế này mang tính lặp lại giãn cách cơ bản và có thể mở rộng thành lịch ôn tập theo thời gian, mức độ ghi nhớ hoặc độ khó.

Tiến độ của người học được lưu theo từng ngôn ngữ. Khi hệ thống lưu câu sai, số câu đúng, số bài hoàn thành và thời gian học, phiên sau có thể tiếp tục từ dữ liệu gần nhất thay vì bắt đầu lại từ đầu.

---

## 2. Kiến trúc dự án

Dự án sử dụng một kiến trúc phân lớp để tránh đặt tất cả logic trong giao diện:

- **Go** quản lý HTTP/API, catalog, mô hình bài học, lưu tiến trình và kiểm thử backend.
- **HTML/CSS/JavaScript** cung cấp giao diện prototype hiện tại và tương tác bài học trong trình duyệt.
- **Python** hỗ trợ nhập dữ liệu học liệu từ CSV sang JSON có thể nạp trong Go.
- **Rust** cung cấp validator độc lập để kiểm tra cấu trúc, trường bắt buộc, loại câu hỏi và đáp án trước khi học liệu được sử dụng.

Kiến trúc mục tiêu sau này có thể chuyển phần frontend sang desktop native, trong khi các service Go vẫn giữ dữ liệu, tiến độ, lịch ôn tập và thư viện bài học.

### Vai trò của từng thành phần ngôn ngữ

#### Go

Go là phần lõi nên được mở rộng tiếp với:

- HTTP/API hoặc desktop bridge.
- Hệ thống import/export bài học.
- Kiểm tra tính hợp lệ của câu hỏi.
- Truy cập tệp dữ liệu và cơ sở dữ liệu nội bộ.
- Quản lý tiến độ theo từng người dùng và từng ngôn ngữ.
- Thuật toán ôn tập giãn cách.
- Kiểm thử unit và integration.
- Build ứng dụng desktop cho từng hệ điều hành.

#### Rust

Rust không bắt buộc cho giao diện desktop nhỏ, nhưng phù hợp cho các tác vụ cần độ tin cậy cao như:

- Validator/CLI kiểm tra gói học liệu.
- Xử lý dữ liệu hàng loạt.
- Công cụ đóng gói hoặc sinh lesson pack.
- Các thành phần hiệu năng cao có thể được gọi bởi Go hoặc Python.

#### Python

Python phù hợp để hỗ trợ quá trình soạn thảo học liệu:

- Chuyển CSV sang lesson pack JSON.
- Chuẩn hóa văn bản và dữ liệu Unicode.
- Kiểm tra trùng từ/câu hỏi.
- Sinh bản dịch mẫu phục vụ nhập liệu.
- Công cụ phân tích độ khó hoặc thống kê nội dung.

Python không phải lớp chạy chính của ứng dụng desktop và không tự đảm bảo độ chính xác của bản dịch.

#### HTML/CSS/JavaScript

Các tệp web hiện là prototype giao diện desktop-style trong trình duyệt. Chúng có thể được tái sử dụng trong desktop shell, nhưng không nên bị nhầm với ứng dụng desktop native. Phiên bản native phải có cửa sổ ứng dụng, vòng đời process và quy trình build riêng thay vì phụ thuộc việc mở localhost trên trình duyệt.

---

## 3. Chạy ứng dụng web hiện tại

Yêu cầu môi trường:

- Go 1.22 trở lên.
- Trình duyệt hiện đại.
- Đặt quyền ghi cho thư mục dữ liệu nếu lưu tiến độ ra tệp.

### Chạy từ mã nguồn

```bash
go test ./...
go run .
```

Mở địa chỉ:

```text
http://localhost:8080
```

Máy chủ hiện chỉ nên lắng nghe trên `127.0.0.1` để tránh tự động mở dịch vụ ra mạng LAN.

### Các biến môi trường

| Biến môi trường | Mặc định | Mục đích |
|---|---|---|
| `PORT` | `8080` | Cổng HTTP của bản prototype |
| `LINGUA_DATA_DIR` | `data` | Thư mục lưu tiến trình |
| `LESSONS_FILE` | Không bắt buộc | Đường dẫn gói bài học JSON tùy chỉnh |

Ví dụ:

```bash
PORT=8090 LINGUA_DATA_DIR=.lingua-data LESSONS_FILE=data/lessons.json go run .
```

---

## 4. API backend hiện tại

Các endpoint JSON chính:

### Kiểm tra sức khỏe

```text
GET /api/health
```

Trả về trạng thái máy chủ và có thể được dùng trong kiểm thử hoặc script khởi động.

### Danh mục ngôn ngữ

```text
GET /api/languages
```

Trả danh sách ngôn ngữ mẫu đang có trong catalog.

### Danh sách bài học

```text
GET /api/lessons?language=en
```

Trả về các bài thuộc ngôn ngữ được yêu cầu.

### Chi tiết bài học

```text
GET /api/lessons/{id}?language=en
```

Trả toàn bộ câu hỏi của một bài học theo ID và mã ngôn ngữ.

### Đọc tiến độ

```text
GET /api/progress?language=en
```

Trả tiến độ đã lưu cho một ngôn ngữ cụ thể.

### Cập nhật tiến độ

```text
PUT /api/progress
Content-Type: application/json
```

Ví dụ:

```json
{
  "language": "en",
  "completedLessons": 3,
  "correctAnswers": 12,
  "studyMinutes": 25,
  "streakDays": 4
}
```

Backend kiểm tra mã ngôn ngữ, kích thước JSON, giá trị âm và các trường không hợp lệ. Tiến trình được ghi nguyên tử khi có thể để tránh để lại tệp JSON hỏng nếu quá trình ghi bị gián đoạn.

---

## 5. Công cụ tạo và kiểm tra bài học

### Python: CSV sang JSON

Tại thư mục gốc dự án:

```bash
python3 tools/import_lessons.py tools/examples/english_a1.csv data/lessons.json
```

CSV phải có các cột cơ bản:

```text
id,language,title,description,level,durationMinutes,questions
```

Cột `questions` chứa một mảng JSON. Script Python:

- Kiểm tra trường bắt buộc.
- Kiểm tra ID bài học duy nhất.
- Kiểm tra ID câu hỏi duy nhất.
- Kiểm tra loại câu hỏi được hỗ trợ.
- Kiểm tra câu viết có đáp án được phép.
- Kiểm tra câu trắc nghiệm có đúng 4 lựa chọn và chỉ số đáp án hợp lệ.
- Xuất JSON UTF-8 có định dạng dễ đọc.

### Rust: kiểm tra gói bài học

```bash
cd tools/lessoncheck
cargo test
cargo run -- ../../data/lessons.json
```

Validator Rust có thể:

- Từ chối gói rỗng.
- Từ chối bài trùng ID.
- Từ chối câu trùng ID.
- Kiểm tra loại câu hỏi.
- Kiểm tra câu trắc nghiệm có đáp án trong phạm vi 0–3.
- Kiểm tra câu luyện viết có ít nhất một câu trả lời được chấp nhận.

### Nạp gói bài học vào Go

```bash
LESSONS_FILE=data/lessons.json go run .
```

Nếu không đặt `LESSONS_FILE`, ứng dụng dùng bài học mẫu tích hợp trong mã Go.

---

## 6. Cấu trúc thư mục dự án

```text
.
├── api.go                  # Handler HTTP và phản hồi JSON
├── api_test.go             # Kiểm thử API/progress
├── catalog.go              # Catalog ngôn ngữ mẫu
├── go.mod                  # Module Go
├── learning.go             # Mô hình bài học và lịch ôn tập
├── lesson_catalog.go       # Load, lọc và xác thực lesson pack
├── lesson_catalog_test.go  # Kiểm thử catalog bài học
├── main.go                 # Khởi động máy chủ prototype
├── progress.go             # Lưu và đọc tiến độ
├── web/
│   ├── index.html          # Giao diện prototype
│   ├── styles.css          # CSS desktop-style
│   └── app.js              # Tương tác trình duyệt
└── tools/
    ├── README.md
    ├── import_lessons.py
    ├── examples/
    └── lessoncheck/
        ├── Cargo.toml
        └── src/main.rs
```

Cấu trúc dự định có thể được thêm:

```text
cmd/linguadesk/
internal/
  app/
  learning/
  progress/
  desktop/
  translation/
  speech/
desktop/
assets/
  icons/
  audio/
  fonts/
data/
  lessons/
  language-packs/
docs/
```

Việc chia nhỏ thư mục giúp tách cửa sổ desktop, phiên học, nhà kho dữ liệu, dịch thuật, phát âm và bài học mẫu. Đây là cấu trúc nên có thay vì dồn mọi logic vào một tệp duy nhất.

---

## 7. Hỗ trợ ngôn ngữ

Ngôn ngữ trong catalog ban đầu chỉ là ví dụ về một số ngôn ngữ phổ biến. Nó không đại diện cho đầy đủ các ngôn ngữ đang được sử dụng trên thế giới và không có nghĩa rằng mọi ngôn ngữ đều đã có bài học, phát âm hoặc bản dịch chất lượng.

Google Dịch hỗ trợ một số lượng ngôn ngữ nhất định, không phải toàn bộ 7.200 ngôn ngữ hoặc phương ngữ được thống kê theo các nguồn khác nhau. Mỗi ngôn ngữ cần ít nhất:

- Mã ngôn ngữ chuẩn và tên hiển thị.
- Giọng đọc hoặc tệp âm thanh phù hợp.
- Học liệu dịch bằng con người hoặc được kiểm tra.
- Quy tắc trắc nghiệm và viết riêng khi ngôn ngữ không dùng bàn phím Latinh.
- Hỗ trợ IME, font và bảng ký tự nơi cần thiết.
- Kiểm tra câu viết không tách sai các dấu, biến thể chính tả hoặc dạng từ.

Ứng dụng không cung cấp khóa Google Translate và không gọi dịch vụ dịch qua giao diện web chưa được ủy quyền. Việc tích hợp dịch thuật sau này cần tuân thủ điều khoản dịch vụ, chi phí API, giới hạn tốc độ, quyền riêng tư và chính sách lưu dữ liệu.

---

## 8. Phát âm và âm thanh

Bản giao diện có thể dùng Speech Synthesis của trình duyệt hoặc engine giọng đọc có sẵn của hệ điều hành. Cách tiếp cận này phù hợp để demo nhanh, nhưng không thay thế được tệp âm thanh được ghi âm chuyên nghiệp.

Một bản release desktop hoàn chỉnh nên hỗ trợ ba cấp độ phát âm:

1. Giọng đọc hệ thống làm fallback.
2. Tệp MP3/WAV lưu trong package ứng dụng.
3. Giọng online có quyền sử dụng và thông báo rõ ràng cho người dùng.

Hệ thống cần lưu âm thanh theo mã ngôn ngữ, câu hoặc từ để tránh tạo lại dữ liệu cho mỗi lần học.

---

## 9. Thuật ngữ và mô hình dữ liệu

Một bài học có thể được mô tả bằng dữ liệu JSON:

```json
{
  "id": "english-greetings",
  "language": "en",
  "title": "Những câu chào đầu tiên",
  "description": "Chào hỏi và làm quen bằng tiếng Anh.",
  "level": "A1",
  "durationMinutes": 10,
  "questions": []
}
```

Một câu hỏi trắc nghiệm cần ít nhất:

- `id`: định danh duy nhất trong bài.
- `type`: vocab, blank, listen hoặc write.
- `title`: câu hỏi hiển thị.
- `options`: tối đa đúng 4 đáp án với câu trắc nghiệm.
- `answer`: chỉ số đáp án đúng.
- `explanation`: giải thích sau khi trả lời.
- `word`: từ khóa ôn tập.
- `translation`: nghĩa trong ngôn ngữ người học.

Một câu luyện viết có thể dùng mảng `accepted` thay cho một chuỗi duy nhất để chấp nhận nhiều cách diễn đạt đúng.

---

## 10. Tiến trình học

Tiến trình nên được lưu theo từng ngôn ngữ và có thể được mở rộng thành:

- Số bài đã hoàn thành.
- Số câu trả lời đúng/sai.
- Tổng thời gian học.
- Chuỗi ngày học.
- Ngày học gần nhất.
- Từ/câu đang chờ ôn tập.
- Mức độ thành thạo của từng thẻ từ.
- Lần ôn gần nhất và lần ôn tiếp theo.
- Lỗi phổ biến của người dùng.

Lần đầu khởi chạy, ứng dụng có thể tạo dữ liệu mặc định. Sau đó, mỗi hành động hoàn thành bài hoặc ôn tập sẽ cập nhật dữ liệu bằng repository storage cục bộ.

Chế độ người dùng nâng cao có thể đồng bộ dữ liệu qua tài khoản cloud. Khi đó dự án cần cơ chế xác thực, mã hóa, xử lý xung đột đồng bộ và quyền riêng tư rõ ràng. Phiên bản offline không nên phụ thuộc bắt buộc vào tài khoản.

---

## 11. Kiểm thử

Go:

```bash
go test ./...
```

Rust:

```bash
cd tools/lessoncheck
cargo test
cargo run -- ../../data/lessons.json
```

Python:

```bash
python3 tools/import_lessons.py tools/examples/english_a1.csv data/lessons.json
```

Các mục kiểm thử cần tiếp tục bổ sung:

- Validation lesson pack.
- Hành vi câu sai được xếp lại.
- Giới hạn 4 đáp án trắc nghiệm.
- Phím A/B/C/D.
- Lưu tiến độ nguyên tử.
- Lưu nhiều ngôn ngữ riêng biệt.
- Hiển thị lời chào theo giờ.
- Giao diện responsive.
- Hành vi nhập liệu Unicode.
- Bất đồng bộ dữ liệu và xung đ��t tiến độ.

---

## 12. Định hướng desktop native

Dự án đã từng là một ứng dụng web; bước tiếp theo là build cửa sổ desktop native thay cho trình duyệt. Có thể xem xét các lựa chọn:

- **Go + Wails:** dùng Go cho backend và HTML/CSS/JavaScript cho UI native shell.
- **Go + Fyne:** UI cross-platform thuần Go.
- **Rust + Tauri:** dùng Rust làm backend và web frontend.
- **Electron/Phần mở rộng TypeScript:** nền lớn hơn nhưng nặng hơn.

Dù chọn framework nào, kiến trúc nghiệp vụ nên giữ độc lập với lớp cửa sổ để có thể tái sử dụng trên macOS, Windows hoặc Linux.

Ứng dụng desktop cần thêm:

- Icon ứng dụng và metadata.
- Menu, thanh tiêu đề và shortcut.
- Cửa sổ Settings.
- Quyền riêng tư và lưu trữ local.
- Giọng đọc theo ngôn ngữ.
- Bản build 64-bit.
- Installer cho từng hệ điều hành.
- Auto-update có chữ ký.
- Crash reporting tùy chọn.

---

## 13. Các bước phát triển tiếp theo

Đề xuất thứ tự phát triển:

1. Chọn framework desktop chính.
2. Tách UI khỏi HTTP prototype.
3. Đóng gói lesson pack dưới dạng tệp JSON hoặc embedded assets.
4. Thêm routing nội bộ trong app desktop.
5. Thêm model tiến độ theo ngôn ngữ và từ vựng.
6. Thêm thuật toán ôn tập thực tế thay vì shuffle ngẫu nhiên.
7. Thêm âm thanh ghi sẵn cho từng câu hỏi.
8. Thêm bàn phím và shortcut toàn app.
9. Bổ sung nội dung cho từng ngôn ngữ.
10. Viết tài liệu người dùng và tài liệu contributor.
11. Thêm CI build cho Go, Rust và Python.
12. Build installer trên Windows, macOS và Linux.

Không nên tạo hàng nghìn thư mục hoặc hàng nghìn dòng code chỉ để làm GitHub Linguist hiển thị tỷ lệ mong muốn. Độ chi tiết có giá trị khi nó làm cho dữ liệu, kiểm thử, desktop shell, học liệu và bảo trì trở nên rõ ràng hơn.

---

## 14. Đóng góp

Khi đóng góp học liệu hoặc mã nguồn:

- Không commit khóa API hoặc bí mật.
- Không commit dữ liệu cá nhân hoặc tiến trình người dùng thật.
- Chạy kiểm thử Go trước khi mở pull request.
- Chạy validator Rust cho lesson pack.
- Chạy script Python trên dữ liệu UTF-8.
- Tránh commit thư mục build, cache và phụ thuộc máy local.
- Viết tài liệu cho schema mới.
- Giữ câu hỏi, bản dịch và âm thanh trong các tệp dữ liệu thay vì hard-code UI.

---

## 15. Giấy phép

Repository chưa khai báo giấy phép. Trước khi công khai sử dụng thương mại hoặc chấp nhận đóng góp, nên thêm file `LICENSE` rõ ràng để xác định quyền sao chép, sửa đổi và phân phối.

---

## 16. Tóm tắt

Lingua Desk hướng tới một ứng dụng học ngoại ngữ desktop dùng Go làm nền tảng logic, Rust làm công cụ tăng độ tin cậy và Python làm công cụ biên soạn dữ liệu. Bản prototype hiện đã có giao diện, API, lưu tiến trình, bài học mẫu, công cụ nhập dữ liệu và kiểm tra học liệu. Trình duyệt không phải mục tiêu lâu dài; mục tiêu là đóng gói trải nghiệm này thành app máy tính chạy trực tiếp trên thiết bị người dùng.
