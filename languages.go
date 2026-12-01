package main

// language describes one official BIP39 wordlist. File is the name of the list
// in the BIP39 repository, without the .txt extension. Font is the path of a
// TrueType font in the Google Fonts repository, used when the words cannot be
// written with the PDF core fonts; it is empty for Latin-script lists.
// Worksheet holds the worksheet page text in the language of the list.
type language struct {
	Code      string
	Name      string
	File      string
	Font      string
	Worksheet worksheetText
}

// languages lists every official BIP39 wordlist. English comes first because it
// is the default PDF shown on the page.
var languages = []language{
	{
		Code: "en", Name: "English", File: "english",
		Worksheet: worksheetText{
			Title:       "BIP39 mnemonic worksheet",
			Intro:       "Copy each word and its bits from the table, to keep the phrase or to convert between words and binary. All fields are optional.",
			KeyName:     "Key name",
			GeneratedOn: "Generated on",
			WordCount:   "Number of words",
			Production:  "Production",
			Yes:         "Yes",
			No:          "No",
			Notes:       "Notes",
			Word:        "Word",
		},
	},
	{
		Code: "es", Name: "Español", File: "spanish",
		Worksheet: worksheetText{
			Title:       "Hoja de anotación mnemónica BIP39",
			Intro:       "Copie cada palabra y sus bits de la tabla, para guardar la frase o para convertir entre palabras y binario. Todos los campos son opcionales.",
			KeyName:     "Nombre de la clave",
			GeneratedOn: "Generada el",
			WordCount:   "Número de palabras",
			Production:  "Producción",
			Yes:         "Sí",
			No:          "No",
			Notes:       "Notas",
			Word:        "Palabra",
		},
	},
	{
		Code: "fr", Name: "Français", File: "french",
		Worksheet: worksheetText{
			Title:       "Fiche mnémonique BIP39",
			Intro:       "Recopiez chaque mot et ses bits depuis la table, pour conserver la phrase ou convertir entre mots et binaire. Tous les champs sont facultatifs.",
			KeyName:     "Nom de la clé",
			GeneratedOn: "Générée le",
			WordCount:   "Nombre de mots",
			Production:  "Production",
			Yes:         "Oui",
			No:          "Non",
			Notes:       "Notes",
			Word:        "Mot",
		},
	},
	{
		Code: "it", Name: "Italiano", File: "italian",
		Worksheet: worksheetText{
			Title:       "Scheda mnemonica BIP39",
			Intro:       "Copia ogni parola e i suoi bit dalla tabella, per conservare la frase o convertire tra parole e binario. Tutti i campi sono facoltativi.",
			KeyName:     "Nome della chiave",
			GeneratedOn: "Generata il",
			WordCount:   "Numero di parole",
			Production:  "Produzione",
			Yes:         "Sì",
			No:          "No",
			Notes:       "Note",
			Word:        "Parola",
		},
	},
	{
		Code: "pt", Name: "Português", File: "portuguese",
		Worksheet: worksheetText{
			Title:       "Folha de anotação mnemônica BIP39",
			Intro:       "Copie cada palavra e seus bits da tabela, para guardar a frase ou converter entre palavras e binário. Todos os campos são opcionais.",
			KeyName:     "Nome da chave",
			GeneratedOn: "Gerada em",
			WordCount:   "Número de palavras",
			Production:  "Produção",
			Yes:         "Sim",
			No:          "Não",
			Notes:       "Observações",
			Word:        "Palavra",
		},
	},
	{
		Code: "cs", Name: "Čeština", File: "czech",
		Worksheet: worksheetText{
			Title:       "Záznamový list mnemotechnické fráze BIP39",
			Intro:       "Opište z tabulky každé slovo a jeho bity, abyste si frázi uložili nebo ji převedli mezi slovy a dvojkovou soustavou. Všechna pole jsou nepovinná.",
			KeyName:     "Název klíče",
			GeneratedOn: "Datum vytvoření",
			WordCount:   "Počet slov",
			Production:  "Produkční",
			Yes:         "Ano",
			No:          "Ne",
			Notes:       "Poznámky",
			Word:        "Slovo",
		},
	},
	{
		Code: "ja", Name: "日本語", File: "japanese", Font: "ofl/notosansjp/NotoSansJP[wght].ttf",
		Worksheet: worksheetText{
			Title:       "BIP39 ニーモニック記入シート",
			Intro:       "表から各単語とそのビットを書き写し、フレーズの保管や、単語と2進数の相互変換に使います。すべての項目は任意です。",
			KeyName:     "鍵の名前",
			GeneratedOn: "生成日",
			WordCount:   "単語数",
			Production:  "本番用",
			Yes:         "はい",
			No:          "いいえ",
			Notes:       "メモ",
			Word:        "単語",
		},
	},
	{
		Code: "ko", Name: "한국어", File: "korean", Font: "ofl/notosanskr/NotoSansKR[wght].ttf",
		Worksheet: worksheetText{
			Title:       "BIP39 니모닉 기록지",
			Intro:       "표에서 각 단어와 비트를 옮겨 적어 문구를 보관하거나, 단어와 2진수를 서로 변환하는 데 사용하세요. 모든 항목은 선택 사항입니다.",
			KeyName:     "키 이름",
			GeneratedOn: "생성일",
			WordCount:   "단어 수",
			Production:  "실사용",
			Yes:         "예",
			No:          "아니요",
			Notes:       "메모",
			Word:        "단어",
		},
	},
	{
		Code: "zh-cn", Name: "简体中文", File: "chinese_simplified", Font: "ofl/notosanssc/NotoSansSC[wght].ttf",
		Worksheet: worksheetText{
			Title:       "BIP39 助记词记录表",
			Intro:       "从表中抄写每个单词及其比特，用于保存助记词，或在单词与二进制之间相互转换。所有字段均为选填。",
			KeyName:     "密钥名称",
			GeneratedOn: "生成日期",
			WordCount:   "单词数量",
			Production:  "生产环境",
			Yes:         "是",
			No:          "否",
			Notes:       "备注",
			Word:        "单词",
		},
	},
	{
		Code: "zh-tw", Name: "繁體中文", File: "chinese_traditional", Font: "ofl/notosanstc/NotoSansTC[wght].ttf",
		Worksheet: worksheetText{
			Title:       "BIP39 助記詞記錄表",
			Intro:       "從表中抄寫每個單字及其位元，用於保存助記詞，或在單字與二進位之間相互轉換。所有欄位皆為選填。",
			KeyName:     "金鑰名稱",
			GeneratedOn: "產生日期",
			WordCount:   "單字數量",
			Production:  "正式環境",
			Yes:         "是",
			No:          "否",
			Notes:       "備註",
			Word:        "單字",
		},
	},
}

// PDFFile is kept short, since more options will add to it: the language code
// followed by one letter per option, as in bip39-en-d-s.pdf.
func (l language) PDFFile(b bitVariant, s sizeVariant) string {
	return "bip39-" + l.Code + "-" + b.Code + s.Code + ".pdf"
}
