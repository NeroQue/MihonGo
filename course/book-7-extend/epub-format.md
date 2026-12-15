# Reading EPUB files

**Time:** 30 min

This is an extra lesson. It shows how an EPUB file is a zip with a reading order, and how to extract that order.

## What you build

A small reader that opens an EPUB zip, finds the spine, and lists the pages in order.

## Type this

```go
package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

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
	cdata, _ := readZip(z, "META-INF/container.xml")
	var c container
	xml.Unmarshal(cdata, &c)
	opfPath := c.Rootfiles[0].FullPath
	odata, _ := readZip(z, opfPath)
	var o opf
	xml.Unmarshal(odata, &o)
	href := map[string]string{}
	for _, it := range o.Manifest {
		href[it.ID] = it.Href
	}
	base := filepath.Dir(opfPath)
	var out []string
	for _, ir := range o.Spine {
		h := href[ir.IDRef]
		if base != "." {
			h = filepath.ToSlash(filepath.Join(base, h))
		}
		out = append(out, h)
	}
	return out, nil
}

func main() {
	dir, _ := os.MkdirTemp("", "epub")
	path := filepath.Join(dir, "book.epub")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	files := map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="OEBPS/content.opf"/></rootfiles></container>`,
		"OEBPS/content.opf":     `<package><manifest><item id="c1" href="ch1.xhtml"/><item id="c2" href="ch2.xhtml"/></manifest><spine><itemref idref="c1"/><itemref idref="c2"/></spine></package>`,
	}
	for name, body := range files {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	pages, _ := spine(path)
	for i, p := range pages {
		fmt.Printf("page %d: %s\n", i+1, p)
	}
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
- The OPF lists the manifest and the spine (reading order).
- Resolve hrefs against the OPF directory.
EOF
echo done