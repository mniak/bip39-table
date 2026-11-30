package main

import (
	"html/template"
	"os"
)

// The page has no script: each link opens its PDF in the viewer frame.
var indexTemplate = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>BIP39 wordlist in binary</title>
<style>
html, body { height: 100%; margin: 0; }
body { display: flex; flex-direction: column; font-family: system-ui, sans-serif; }
nav { display: flex; flex-wrap: wrap; gap: .25rem 1rem; padding: .5rem 1rem; }
iframe { flex: 1; width: 100%; border: 0; border-top: 1px solid #ccc; }
</style>
</head>
<body>
<nav>
{{- range . }}
<a href="{{ .PDFFile }}" target="viewer" lang="{{ .Code }}" hreflang="{{ .Code }}">{{ .Name }}</a>
{{- end }}
</nav>
<iframe name="viewer" title="BIP39 wordlist PDF" src="{{ (index . 0).PDFFile }}"></iframe>
</body>
</html>
`))

func writeIndex(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := indexTemplate.Execute(f, languages); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
