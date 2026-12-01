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
<option value="{{ .Code }}" lang="{{ .Code }}">{{ .DisplayName }}</option>
{{- end }}
</select>
</label>
<label>Bits
<select name="bits">
{{- range .BitVariants }}
<option value="{{ .Code }}">{{ .Label }}</option>
{{- end }}
</select>
</label>
<label>Size
<select name="size">
{{- range .SizeVariants }}
<option value="{{ .Code }}">{{ .Label }}</option>
{{- end }}
</select>
</label>
<button type="submit" disabled>Apply</button>
</form>
<noscript><nav>
{{- range .NoScriptLinks }}
<a href="{{ .Href }}" target="viewer" lang="{{ .Lang }}">{{ .Label }}</a>
{{- end }}
</nav></noscript>
<iframe name="viewer" title="BIP39 wordlist PDF" src="{{ .Default }}"></iframe>
<script>
const files = {{ .Files }};
const form = document.getElementById("options");
const apply = form.querySelector("button");
const viewer = document.querySelector("iframe");
const selected = () => files[form.elements.language.value][form.elements.bits.value][form.elements.size.value];
let shown = viewer.getAttribute("src");

function updateSizes() {
	const lang = form.elements.language.value;
	const sizeSel = form.elements.size;
	const current = sizeSel.value;
	const valid = files[lang]._sizes;
	sizeSel.innerHTML = "";
	for (const code of valid) {
		const opt = document.createElement("option");
		opt.value = code;
		opt.textContent = files._sizeLabels[code];
		sizeSel.appendChild(opt);
	}
	sizeSel.value = valid.includes(current) ? current : valid[0];
}

form.elements.language.addEventListener("change", () => {
	updateSizes();
	apply.disabled = selected() === shown;
});
form.addEventListener("change", () => { apply.disabled = selected() === shown; });
form.addEventListener("submit", (event) => {
	event.preventDefault();
	shown = selected();
	viewer.src = shown;
	apply.disabled = true;
});
updateSizes();
</script>
</body>
</html>
`))

type indexLink struct {
	Href  string
	Lang  string
	Label string
}

type indexData struct {
	Languages     []language
	BitVariants   []bitVariant
	SizeVariants  []sizeVariant
	Default       string
	Files         map[string]any // language code -> bits code -> size code -> filename; _sizes is the valid size list; _sizeLabels are labels
	NoScriptLinks []indexLink
}

func writeIndex(path string) error {
	// Pre-compute which sizes each language offers.
	sizesPerLang := map[string][]string{}
	for _, lang := range languages {
		var codes []string
		for _, s := range sizeVariants {
			if s.exclude != nil && s.exclude(lang) {
				continue
			}
			codes = append(codes, s.Code)
		}
		sizesPerLang[lang.Code] = codes
	}

	sizeLabels := map[string]string{}
	for _, s := range sizeVariants {
		sizeLabels[s.Code] = s.Label
	}

	files := map[string]any{}
	files["_sizeLabels"] = sizeLabels

	var noScriptLinks []indexLink
	for _, lang := range languages {
		bitsMap := map[string]any{}
		bitsMap["_sizes"] = sizesPerLang[lang.Code]
		for _, v := range bitVariants {
			sizesMap := map[string]string{}
			for _, s := range sizeVariants {
				if s.exclude != nil && s.exclude(lang) {
					continue
				}
				sizesMap[s.Code] = lang.PDFFile(v, s)
			}
			bitsMap[v.Code] = sizesMap
		}
		files[lang.Code] = bitsMap

		for _, b := range bitVariants {
			for _, s := range sizeVariants {
				if s.exclude != nil && s.exclude(lang) {
					continue
				}
				noScriptLinks = append(noScriptLinks, indexLink{
					Href:  lang.PDFFile(b, s),
					Lang:  lang.Code,
					Label: lang.Name + " (" + b.Label + ", " + s.Label + ")",
				})
			}
		}
	}

	data := indexData{
		Languages:     languages,
		BitVariants:   bitVariants,
		SizeVariants:  sizeVariants,
		Default:       languages[0].PDFFile(bitVariants[0], sizeVariants[0]),
		Files:         files,
		NoScriptLinks: noScriptLinks,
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
