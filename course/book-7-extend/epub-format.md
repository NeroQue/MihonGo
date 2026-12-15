# 100. Reading EPUB files

**Time:** 60 min
**Builds on:** [Lesson 38 ,  The file system](../book-7-extend/74-pages.md) and [Lesson 74 ,  Pages](../book-7-extend/74-pages.md). You need: a zip archive and an XML parser.

An EPUB file is a zip archive with a fixed structure. The reader must find the reading order (the spine) and present each item as a page. Unlike a [[CBZ](../reference/glossary.md#cbz)](../reference/glossary.md#cbz), the pages are HTML documents, not images.

## What you build

![epub-format](../images/epub-format.png)

You build a format detector and page extractor for EPUB. `Detect` recognises an EPUB by extension or by the presence of `META-INF/container.xml`. `Pages` returns one entry per spine item, in reading order.

The app file is `internal/formats/formats.go`, extended with `KindEPUB`. Later lessons add rendering for XHTML pages.

Three decisions matter. First, detect by content, not just extension: a zip with `META-INF/container.xml` is an EPUB even when renamed. Second, resolve hrefs against the OPF directory, not the zip root. Third, an empty spine is an error, not an empty list.

## Type this

Start with detection. An EPUB is a zip whose first bytes are `PK` and which contains `META-INF/container.xml`.

```go
package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func isEPUBZip(path string) bool {
	z, err := zip.OpenReader(path)
	if err != nil {
		return false
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == "META-INF/container.xml" {
			return true
		}
	}
	return false
}
```

The container points to the OPF file, which holds the manifest and the spine.

```go
type container struct {
	Rootfiles []struct {
		FullPath string `xml:"full-path,attr"`
	} `xml:"rootfiles>rootfile"`
}

type opf struct {
	Manifest []struct {
		ID   string `xml:"id,attr"`
		Href string `xml:"href,attr"`
	} `xml:"manifest>item"`
	Spine []struct {
		IDRef string `xml:"idref,attr"`
	} `xml:"spine>itemref"`
}
```

Read the container, then the OPF.

```go
func readZip(z *zip.ReadCloser, name string) ([]byte, error) {
	for _, f := range z.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(rc)
		}
	}
	return nil, fmt.Errorf("missing %s", name)
}

func spine(path string) ([]string, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	cdata, err := readZip(z, "META-INF/container.xml")
	if err != nil {
		return nil, err
	}
	var c container
	if err := xml.Unmarshal(cdata, &c); err != nil {
		return nil, err
	}
	if len(c.Rootfiles) == 0 {
		return nil, fmt.Errorf("epub: no rootfile")
	}
	opfPath := c.Rootfiles[0].FullPath
	odata, err := readZip(z, opfPath)
	if err != nil {
		return nil, err
	}
	var o opf
	if err := xml.Unmarshal(odata, &o); err != nil {
		return nil, err
	}
	href := map[string]string{}
	for _, it := range o.Manifest {
		href[it.ID] = it.Href
	}
	base := filepath.Dir(opfPath)
	if base == "." {
		base = ""
	}
	var out []string
	for _, ir := range o.Spine {
		h := href[ir.IDRef]
		if h == "" {
			continue
		}
		if base != "" {
			h = filepath.ToSlash(filepath.Join(base, h))
		}
		out = append(out, h)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("epub: empty spine")
	}
	return out, nil
}
```

Detection combines extension and content.

```go
func detect(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".epub") {
		return "epub"
	}
	if isEPUBZip(path) {
		return "epub"
	}
	return "unknown"
}
```

## See this

```
page 1: OEBPS/ch1.xhtml
page 2: OEBPS/ch2.xhtml
```

## What you learned

- An EPUB is a zip archive.
- META-INF/container.xml points to the OPF file.
- The OPF lists the manifest and the spine.
- Resolve hrefs against the OPF directory.
- Detect by content, not only by extension.

## Your task

Extend `internal/formats/formats.go` with `KindEPUB`. Implement detection, `Pages` and `countPages` for EPUB. Write tests for: detect by extension, detect by zip, pages count, spine order. Run `go test ./internal/formats/`.
EOF
echo done