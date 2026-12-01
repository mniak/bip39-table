package main

import (
	"html/template"
	"os"
)

// The page shows one PDF at a time. Changing the options only enables the
// Apply button, so a PDF is downloaded only when the reader asks for it.
var indexTemplate = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>BIP39 wordlist in binary</title>
<style>
html, body { height: 100%; margin: 0; }
body { display: flex; flex-direction: column; font-family: system-ui, sans-serif; }
form, noscript nav { display: flex; flex-wrap: wrap; align-items: center; gap: .5rem 1rem; padding: .5rem 1rem; }
iframe { flex: 1; width: 100%; border: 0; border-top: 1px solid #ccc; }
</style>
</head>
<body>
<form id="options" autocomplete="off">
<label>Language
<select name="language">
{{- range .Languages }}
<option value="{{ .Code }}" lang="{{ .Code }}">{{ .Name }}</option>
{{- end }}
</select>
</label>
<label>Bits
<select name="bits">
{{- range .Variants }}
<option value="{{ .Code }}">{{ .Label }}</option>
{{- end }}
</select>
</label>
<button type="submit" disabled>Apply</button>
</form>
<noscript><nav>
{{- range $lang := .Languages }}{{ range $.Variants }}
<a href="{{ $lang.PDFFile . }}" target="viewer" lang="{{ $lang.Code }}">{{ $lang.Name }} ({{ .Label }})</a>
{{- end }}{{ end }}
</nav></noscript>
<iframe name="viewer" title="BIP39 wordlist PDF" src="{{ .Default }}"></iframe>
<script>
const files = {{ .Files }};
const form = document.getElementById("options");
const apply = form.querySelector("button");
const viewer = document.querySelector("iframe");
const selected = () => files[form.elements.language.value][form.elements.bits.value];
let shown = viewer.getAttribute("src");
form.addEventListener("change", () => { apply.disabled = selected() === shown; });
form.addEventListener("submit", (event) => {
	event.preventDefault();
	shown = selected();
	viewer.src = shown;
	apply.disabled = true;
});
</script>
</body>
</html>
`))

type indexData struct {
	Languages []language
	Variants  []bitVariant
	Default   string
	Files     map[string]map[string]string // language code, then variant code
}

func writeIndex(path string) error {
	data := indexData{
		Languages: languages,
		Variants:  bitVariants,
		Default:   languages[0].PDFFile(bitVariants[0]),
		Files:     map[string]map[string]string{},
	}
	for _, lang := range languages {
		data.Files[lang.Code] = map[string]string{}
		for _, v := range bitVariants {
			data.Files[lang.Code][v.Code] = lang.PDFFile(v)
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := indexTemplate.Execute(f, data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
