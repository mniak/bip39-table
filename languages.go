package main

// language describes one official BIP39 wordlist. Code is both the language
// code used by Hugo and the URL segment (for example, /es/). File is the name
// of the list in the BIP39 repository, without the .txt extension.
type language struct {
	Code string
	Name string
	File string
}

// languages lists every official BIP39 wordlist. English comes first because it
// is the default language and lives at the site root.
var languages = []language{
	{"en", "English", "english"},
	{"es", "Español", "spanish"},
	{"fr", "Français", "french"},
	{"it", "Italiano", "italian"},
	{"pt", "Português", "portuguese"},
	{"cs", "Čeština", "czech"},
	{"ja", "日本語", "japanese"},
	{"ko", "한국어", "korean"},
	{"zh-cn", "简体中文", "chinese_simplified"},
	{"zh-tw", "繁體中文", "chinese_traditional"},
}
