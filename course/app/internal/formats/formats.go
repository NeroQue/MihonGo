package formats

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"example.com/yomu/internal/domain"
)

type Kind int

const (
	KindUnknown Kind = iota
	KindFolder
	KindCBZ
	KindPDF
	KindEPUB
	KindImage
)

var ErrPDFUnsupported = errors.New("PDF pages need the optional PDF engine")

func (k Kind) String() string {
	switch k {
	case KindFolder:
		return "folder"
	case KindCBZ:
		return "cbz"
	case KindPDF:
		return "pdf"
	case KindEPUB:
		return "epub"
	case KindImage:
		return "image"
	default:
		return "unknown"
	}
}

func Detect(path string) (Kind, error) {
	info, err := os.Stat(path)
	if err != nil {
		return KindUnknown, err
	}
	if info.IsDir() {
		return KindFolder, nil
	}
	if strings.EqualFold(filepath.Ext(path), ".epub") {
		return KindEPUB, nil
	}
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		return KindPDF, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return KindUnknown, err
	}
	defer f.Close()
	head := make([]byte, 8)
	n, _ := f.Read(head)
	head = head[:n]
	switch {
	case strings.HasPrefix(string(head), "%PDF-"):
		return KindPDF, nil
	case len(head) >= 4 && head[0] == 'P' && head[1] == 'K' && isEPUBZip(path):
		return KindEPUB, nil
	case len(head) >= 4 && head[0] == 'P' && head[1] == 'K':
		return KindCBZ, nil
	case isImageName(path):
		return KindImage, nil
	case strings.EqualFold(filepath.Ext(path), ".pdf"):
		return KindPDF, nil
	case strings.EqualFold(filepath.Ext(path), ".epub"):
		return KindEPUB, nil
	case len(head) >= 4 && head[0] == 'P' && head[1] == 'K' && isEPUBZip(path):
		return KindEPUB, nil
	default:
		return KindUnknown, nil
	}
}

func ScanSeries(root string) (domain.Series, []domain.Chapter, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return domain.Series{}, nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return domain.Series{}, nil, err
	}
	s := domain.Series{
		ID:        domain.LocalSeriesID(abs),
		Title:     strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)),
		Origin:    domain.OriginLocal,
		LocalPath: abs,
	}
	if !info.IsDir() {
		n, err := countPages(abs)
		if err != nil {
			return domain.Series{}, nil, err
		}
		s.LocalPath = filepath.Dir(abs)
		ch := domain.Chapter{
			ID:        domain.LocalChapterID(s.ID, filepath.Base(abs)),
			SeriesID:  s.ID,
			Number:    "1",
			SortKey:   1,
			Title:     s.Title,
			PageCount: n,
			LocalPath: abs,
		}
		return s, []domain.Chapter{ch}, nil
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return domain.Series{}, nil, err
	}
	var chapters []domain.Chapter
	for _, e := range entries {
		full := filepath.Join(abs, e.Name())
		if e.IsDir() {
			n, err := countImages(full)
			if err != nil || n == 0 {
				continue
			}
			chapters = append(chapters, domain.Chapter{
				ID:        domain.LocalChapterID(s.ID, e.Name()),
				SeriesID:  s.ID,
				Number:    e.Name(),
				SortKey:   domain.ParseChapterNumber(e.Name()),
				PageCount: n,
				LocalPath: full,
			})
			continue
		}
		kind, err := Detect(full)
		if err != nil || (kind != KindCBZ && kind != KindEPUB) {
			continue
		}
		n, err := countPages(full)
		if err != nil {
			return domain.Series{}, nil, err
		}
		chapters = append(chapters, domain.Chapter{
			ID:        domain.LocalChapterID(s.ID, e.Name()),
			SeriesID:  s.ID,
			Number:    strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())),
			SortKey:   domain.ParseChapterNumber(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))),
			PageCount: n,
			LocalPath: full,
		})
	}
	if len(chapters) == 0 {
		n, err := countImages(abs)
		if err != nil {
			return domain.Series{}, nil, err
		}
		if n == 0 {
			return domain.Series{}, nil, fmt.Errorf("no chapters or images in %s", abs)
		}
		chapters = append(chapters, domain.Chapter{
			ID:        domain.LocalChapterID(s.ID, "chapter-1"),
			SeriesID:  s.ID,
			Number:    "1",
			SortKey:   1,
			PageCount: n,
			LocalPath: abs,
		})
	}
	sortChapters(chapters)
	return s, chapters, nil
}

func Pages(path string) ([]domain.PageRef, error) {
	kind, err := Detect(path)
	if err != nil {
		return nil, err
	}
	switch kind {
	case KindFolder:
		files, err := imageFiles(path)
		if err != nil {
			return nil, err
		}
		out := make([]domain.PageRef, len(files))
		for i, f := range files {
			out[i] = domain.PageRef{Index: i, Path: f}
		}
		return out, nil
	case KindCBZ:
		return zipPages(path)
	case KindEPUB:
		return epubPages(path)
	case KindPDF:
		return nil, ErrPDFUnsupported
	case KindImage:
		return []domain.PageRef{{Index: 0, Path: path}}, nil
	default:
		return nil, fmt.Errorf("unknown format: %s", path)
	}
}

func countPages(path string) (int, error) {
	kind, err := Detect(path)
	if err != nil {
		return 0, err
	}
	switch kind {
	case KindFolder:
		return countImages(path)
	case KindCBZ:
		pages, err := zipPages(path)
		return len(pages), err
	case KindEPUB:
		pages, err := epubPages(path)
		return len(pages), err
	case KindPDF:
		return 0, ErrPDFUnsupported
	case KindImage:
		return 1, nil
	default:
		return 0, fmt.Errorf("unknown format: %s", path)
	}
}

func countImages(dir string) (int, error) {
	files, err := imageFiles(dir)
	return len(files), err
}

func imageFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if isImageName(path) {
			out = append(out, path)
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		return naturalLess(out[i], out[j])
	})
	return out, err
}

func zipPages(path string) ([]domain.PageRef, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	var names []string
	for _, f := range z.File {
		if f.FileInfo().IsDir() || !isImageName(f.Name) {
			continue
		}
		names = append(names, f.Name)
	}
	sort.Slice(names, func(i, j int) bool { return naturalLess(names[i], names[j]) })
	out := make([]domain.PageRef, len(names))
	for i, n := range names {
		out[i] = domain.PageRef{Index: i, Path: n}
	}
	return out, nil
}

func isImageName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return true
	}
	return false
}

func sortChapters(chapters []domain.Chapter) {
	sort.Slice(chapters, func(i, j int) bool {
		a, b := chapters[i], chapters[j]
		if a.SortKey != b.SortKey {
			if a.SortKey < 0 {
				return false
			}
			if b.SortKey < 0 {
				return true
			}
			return a.SortKey < b.SortKey
		}
		return naturalLess(a.Number, b.Number)
	})
}

func naturalLess(a, b string) bool {
	a, b = filepath.Base(a), filepath.Base(b)
	for a != "" && b != "" {
		if isDigit(a[0]) && isDigit(b[0]) {
			var ai, bi int
			for ai < len(a) && isDigit(a[ai]) {
				ai++
			}
			for bi < len(b) && isDigit(b[bi]) {
				bi++
			}
			an, bn := a[:ai], b[:bi]
			an = strings.TrimLeft(an, "0")
			bn = strings.TrimLeft(bn, "0")
			if len(an) != len(bn) {
				return len(an) < len(bn)
			}
			if an != bn {
				return an < bn
			}
			a, b = a[ai:], b[bi:]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// isEPUBZip reports whether a zip archive contains an EPUB container.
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

// epubSpine returns the resolved zip entry names for an EPUB's reading order.
func epubSpine(path string) ([]string, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()

	// find container.xml
	var containerData []byte
	for _, f := range z.File {
		if f.Name == "META-INF/container.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			b, _ := io.ReadAll(rc)
			rc.Close()
			containerData = b
			break
		}
	}
	if containerData == nil {
		return nil, fmt.Errorf("epub: missing container.xml")
	}
	type rootfile struct {
		FullPath string `xml:"full-path,attr"`
	}
	type container struct {
		Rootfiles []rootfile `xml:"rootfiles>rootfile"`
	}
	var c container
	if err := xml.Unmarshal(containerData, &c); err != nil {
		return nil, err
	}
	if len(c.Rootfiles) == 0 {
		return nil, fmt.Errorf("epub: no rootfile")
	}
	opfPath := c.Rootfiles[0].FullPath

	// read OPF
	var opfData []byte
	for _, f := range z.File {
		if f.Name == opfPath {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			b, _ := io.ReadAll(rc)
			rc.Close()
			opfData = b
			break
		}
	}
	if opfData == nil {
		return nil, fmt.Errorf("epub: missing opf %s", opfPath)
	}

	type manifestItem struct {
		ID    string `xml:"id,attr"`
		Href  string `xml:"href,attr"`
	}
	type itemref struct {
		IDRef string `xml:"idref,attr"`
	}
	type opf struct {
		Manifest []manifestItem `xml:"manifest>item"`
		Spine    []itemref      `xml:"spine>itemref"`
	}
	var o opf
	if err := xml.Unmarshal(opfData, &o); err != nil {
		return nil, err
	}
	hrefByID := map[string]string{}
	for _, it := range o.Manifest {
		hrefByID[it.ID] = it.Href
	}
	baseDir := filepath.Dir(opfPath)
	if baseDir == "." {
		baseDir = ""
	}
	var out []string
	for _, ir := range o.Spine {
		href, ok := hrefByID[ir.IDRef]
		if !ok {
			continue
		}
		entry := href
		if baseDir != "" {
			entry = filepath.ToSlash(filepath.Join(baseDir, href))
		}
		out = append(out, entry)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("epub: empty spine")
	}
	return out, nil
}

func epubPages(path string) ([]domain.PageRef, error) {
	spine, err := epubSpine(path)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PageRef, len(spine))
	for i, e := range spine {
		out[i] = domain.PageRef{Index: i, Path: e}
	}
	return out, nil
}
