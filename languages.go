package main

// language describes one official BIP39 wordlist. File is the name of the list
// in the BIP39 repository, without the .txt extension. Font is the path of a
// TrueType font in the Google Fonts repository, used when the words cannot be
// written with the PDF core fonts; it is empty for Latin-script lists.
type language struct {
	Code string
	Name string
	File string
	Font string
}

// languages lists every official BIP39 wordlist. English comes first because it
// is the default PDF shown on the page.
var languages = []language{
	{"en", "English", "english", ""},
	{"es", "Español", "spanish", ""},
	{"fr", "Français", "french", ""},
	{"it", "Italiano", "italian", ""},
	{"pt", "Português", "portuguese", ""},
	{"cs", "Čeština", "czech", ""},
	{"ja", "日本語", "japanese", "ofl/notosansjp/NotoSansJP[wght].ttf"},
	{"ko", "한국어", "korean", "ofl/notosanskr/NotoSansKR[wght].ttf"},
	{"zh-cn", "简体中文", "chinese_simplified", "ofl/notosanssc/NotoSansSC[wght].ttf"},
	{"zh-tw", "繁體中文", "chinese_traditional", "ofl/notosanstc/NotoSansTC[wght].ttf"},
}

func (l language) PDFFile() string {
	return "bip39_" + l.File + ".pdf"
}
