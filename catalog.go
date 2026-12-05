package main

// language is a Translate-style language option shown by the client. The
// catalog is deliberately explicit: listing a language is not a claim that
// every lesson has already been translated or that Google Translate supports it.
type language struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Flag string `json:"flag"`
}

var languages = []language{
	{Code: "en", Name: "Tiếng Anh", Flag: "🇬🇧"},
	{Code: "ja", Name: "Tiếng Nhật", Flag: "🇯🇵"},
	{Code: "ko", Name: "Tiếng Hàn", Flag: "🇰🇷"},
	{Code: "fr", Name: "Tiếng Pháp", Flag: "🇫🇷"},
	{Code: "es", Name: "Tiếng Tây Ban Nha", Flag: "🇪🇸"},
	{Code: "de", Name: "Tiếng Đức", Flag: "🇩🇪"},
	{Code: "zh", Name: "Tiếng Trung", Flag: "🇨🇳"},
	{Code: "it", Name: "Tiếng Ý", Flag: "🇮🇹"},
	{Code: "pt", Name: "Tiếng Bồ Đào Nha", Flag: "🇧🇷"},
	{Code: "th", Name: "Tiếng Thái", Flag: "🇹🇭"},
	{Code: "vi", Name: "Tiếng Việt", Flag: "🇻🇳"},
	{Code: "ru", Name: "Tiếng Nga", Flag: "🇷🇺"},
	{Code: "ar", Name: "Tiếng Ả Rập", Flag: "🇸🇦"},
	{Code: "hi", Name: "Tiếng Hindi", Flag: "🇮🇳"},
	{Code: "id", Name: "Tiếng Indonesia", Flag: "🇮🇩"},
}

func findLanguage(code string) (language, bool) {
	for _, item := range languages {
		if item.Code == code {
			return item, true
		}
	}
	return language{}, false
}
