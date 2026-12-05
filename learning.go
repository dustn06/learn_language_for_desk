package main

import "time"

type lesson struct {
	ID          string     `json:"id"`
	Language    string     `json:"language"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Level       string     `json:"level"`
	Duration    int        `json:"durationMinutes"`
	Questions   []question `json:"questions"`
}

type question struct {
	ID            string   `json:"id"`
	Type          string   `json:"type"`
	Title         string   `json:"title"`
	Prompt        string   `json:"prompt,omitempty"`
	Hint          string   `json:"hint,omitempty"`
	Sentence      string   `json:"sentence,omitempty"`
	AudioText     string   `json:"audioText,omitempty"`
	WritingPrompt string   `json:"writingPrompt,omitempty"`
	Options       []string `json:"options,omitempty"`
	Answer        int      `json:"answer,omitempty"`
	Accepted      []string `json:"accepted,omitempty"`
	Explanation   string   `json:"explanation"`
	Word          string   `json:"word"`
	Translation   string   `json:"translation"`
}

func demoLesson() lesson {
	return lesson{
		ID:          "demo",
		Language:    "en",
		Title:       "Những câu chào đầu tiên",
		Description: "Chào hỏi, giới thiệu bản thân và những từ đầu tiên.",
		Level:       "A1",
		Duration:    10,
		Questions: []question{
			{ID: "hello", Type: "vocab", Title: "Từ này có nghĩa là gì?", Prompt: "hello", Hint: "Chọn nghĩa tiếng Việt phù hợp nhất.", Options: []string{"Xin chào", "Tạm biệt", "Cảm ơn", "Làm ơn"}, Answer: 0, Explanation: "“Hello” có nghĩa là “Xin chào”.", Word: "hello", Translation: "xin chào"},
			{ID: "thank", Type: "blank", Title: "Hoàn thành câu", Hint: "Chọn từ còn thiếu trong câu.", Sentence: "Thank you ___ your help.", Options: []string{"at", "for", "on", "by"}, Answer: 1, Explanation: "Ta nói “Thank you for your help.”", Word: "thank you", Translation: "cảm ơn"},
			{ID: "listen", Type: "listen", Title: "Bạn nghe được từ nào?", Hint: "Nghe đoạn âm thanh rồi chọn đáp án.", AudioText: "Good morning", Options: []string{"Good night", "Good morning", "Good evening", "Goodbye"}, Answer: 1, Explanation: "Bạn vừa nghe “Good morning” — Chào buổi sáng.", Word: "good morning", Translation: "chào buổi sáng"},
			{ID: "write", Type: "write", Title: "Luyện viết câu", Hint: "Dịch câu sau sang tiếng Anh.", WritingPrompt: "Tôi thích học tiếng Anh.", Accepted: []string{"i like learning english", "i love learning english", "i like to learn english"}, Explanation: "Bạn có thể viết “I like learning English.”", Word: "learning", Translation: "việc học"},
			{ID: "please", Type: "vocab", Title: "Từ này có nghĩa là gì?", Prompt: "please", Hint: "Chọn nghĩa tiếng Việt phù hợp nhất.", Options: []string{"Xin lỗi", "Làm ơn / vui lòng", "Chào buổi sáng", "Tạm biệt"}, Answer: 1, Explanation: "“Please” có nghĩa là “Làm ơn” hoặc “Vui lòng”.", Word: "please", Translation: "làm ơn"},
			{ID: "name", Type: "blank", Title: "Hoàn thành câu", Hint: "Chọn từ còn thiếu trong câu.", Sentence: "My ___ is Anna.", Options: []string{"name", "good", "thank", "please"}, Answer: 0, Explanation: "“My name is Anna.” có nghĩa là “Tên tôi là Anna.”", Word: "name", Translation: "tên"},
			{ID: "bye", Type: "listen", Title: "Bạn nghe được câu nào?", Hint: "Phát lại đoạn nghe rồi chọn đáp án.", AudioText: "See you later", Options: []string{"See you later", "Thank you very much", "How are you?", "Nice to meet you"}, Answer: 0, Explanation: "“See you later” có nghĩa là “Hẹn gặp lại sau nhé”.", Word: "see you later", Translation: "hẹn gặp lại sau"},
			{ID: "water", Type: "vocab", Title: "Từ này có nghĩa là gì?", Prompt: "water", Hint: "Chọn nghĩa tiếng Việt phù hợp nhất.", Options: []string{"Nước", "Nhà", "Bạn bè", "Thức ăn"}, Answer: 0, Explanation: "“Water” có nghĩa là “Nước”.", Word: "water", Translation: "nước"},
		},
	}
}

// nextReviewTime applies a compact spaced-repetition schedule. A correct answer
// advances the interval; an incorrect answer moves the card back to the queue.
func nextReviewTime(correctStreak int, now time.Time) time.Time {
	intervals := []time.Duration{10 * time.Minute, 1 * time.Hour, 24 * time.Hour, 72 * time.Hour, 7 * 24 * time.Hour, 30 * 24 * time.Hour}
	index := correctStreak
	if index < 0 {
		index = 0
	}
	if index >= len(intervals) {
		index = len(intervals) - 1
	}
	return now.Add(intervals[index])
}
