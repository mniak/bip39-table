package main

import (
	"html/template"
	"os"
)

// The page shows one PDF at a time. Changing the options only enables the
// Apply button, so a PDF is downloaded only when the reader asks for it.
var indexTemplate = template.Must(template.ParseFiles("site-template.html"))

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
