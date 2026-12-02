package sitemap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.laravel.com/web"
)

// Renderer replaces the PHP package's publishable sitemap views.
// Implementations must not mutate their input documents.
type Renderer interface {
	RenderSitemap(*Sitemap) (string, error)
	RenderIndex(*Index) (string, error)
}

// Disk is implemented by Laravel's *storage.Disk and custom storage adapters.
type Disk interface {
	Put(context.Context, string, []byte) error
}

// Sitemap is an editable collection of URLs. Documents are not safe for concurrent mutation.
type Sitemap struct {
	BaseURL     string
	Stylesheet  string
	MaximumTags int
	Renderer    Renderer
	Clock       func(context.Context) time.Time
	tags        []*URL
}

type Index struct {
	BaseURL    string
	Stylesheet string
	Renderer   Renderer
	Clock      func(context.Context) time.Time
	tags       []*Entry
}

// NewSitemap creates a document. Render validates the explicit HTTP(S) base URL.
func NewSitemap(baseURL string) *Sitemap {
	return &Sitemap{BaseURL: baseURL, Renderer: XMLRenderer{}, Clock: func(context.Context) time.Time { return time.Now() }}
}
func NewIndex(baseURL string) *Index {
	return &Index{BaseURL: baseURL, Renderer: XMLRenderer{}, Clock: func(context.Context) time.Time { return time.Now() }}
}

// Add ignores nil and blank tags. The first tag for each original URL wins.
func (s *Sitemap) Add(tags ...*URL) *Sitemap {
	for _, tag := range tags {
		if tag != nil && strings.TrimSpace(tag.Loc) != "" {
			s.tags = append(s.tags, tag)
		}
	}
	return s
}
func (s *Sitemap) AddURLs(urls ...string) *Sitemap {
	for _, loc := range urls {
		s.Add(NewURL(loc))
	}
	return s
}
func (s *Sitemap) AddModels(models ...Sitemapable) *Sitemap {
	for _, model := range models {
		s.Add(model.ToSitemapTags()...)
	}
	return s
}

// Tags returns the nonblank, unique tags in output order. Their metadata remains editable.
func (s *Sitemap) Tags() []*URL {
	seen := make(map[string]bool)
	var tags []*URL
	for _, tag := range s.tags {
		if strings.TrimSpace(tag.Loc) != "" && !seen[tag.Loc] {
			seen[tag.Loc] = true
			tags = append(tags, tag)
		}
	}
	return tags
}
func (s *Sitemap) GetURL(loc string) *URL {
	for _, tag := range s.tags {
		if tag.Loc == loc {
			return tag
		}
	}
	return nil
}
func (s *Sitemap) HasURL(loc string) bool { return s.GetURL(loc) != nil }
func (s *Sitemap) Sort() *Sitemap {
	slices.SortStableFunc(s.tags, func(a, b *URL) int { return strings.Compare(a.Loc, b.Loc) })
	return s
}
func (s *Sitemap) MaxTagsPerSitemap(maximum int) *Sitemap { s.MaximumTags = maximum; return s }
func (s *Sitemap) SetStylesheet(url string) *Sitemap      { s.Stylesheet = url; return s }

// Render always produces one URL set. Only file and disk writes split documents.
func (s *Sitemap) Render() (string, error) { return s.Renderer.RenderSitemap(s) }
func (s *Sitemap) Response() *web.Response {
	xml, err := s.Render()
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml).WithHeader("Content-Type", "text/xml")
}

func (i *Index) Add(entries ...*Entry) *Index { i.tags = append(i.tags, entries...); return i }
func (i *Index) AddURLs(ctx context.Context, urls ...string) *Index {
	for _, loc := range urls {
		i.Add(NewEntry(loc, i.Clock(ctx)))
	}
	return i
}
func (i *Index) Tags() []*Entry { return slices.Clone(i.tags) }
func (i *Index) GetSitemap(loc string) *Entry {
	for _, tag := range i.tags {
		if tag != nil && tag.Loc == loc {
			return tag
		}
	}
	return nil
}
func (i *Index) HasSitemap(loc string) bool      { return i.GetSitemap(loc) != nil }
func (i *Index) SetStylesheet(url string) *Index { i.Stylesheet = url; return i }
func (i *Index) Render() (string, error)         { return i.Renderer.RenderIndex(i) }
func (i *Index) Response() *web.Response {
	xml, err := i.Render()
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml).WithHeader("Content-Type", "text/xml")
}

type outputFile struct{ path, xml string }

func (s *Sitemap) files(ctx context.Context, path, urlPath string, forceIndex bool) ([]outputFile, error) {
	if s.MaximumTags < 0 {
		return nil, fmt.Errorf("sitemap: maximum tags cannot be negative")
	}
	tags := s.Tags()
	if s.MaximumTags == 0 || (!forceIndex && len(tags) <= s.MaximumTags) {
		xml, err := s.Render()
		return []outputFile{{path, xml}}, err
	}
	index := NewIndex(s.BaseURL).SetStylesheet(s.Stylesheet)
	index.Renderer = s.Renderer
	index.Clock = s.Clock
	var files []outputFile
	for start, number := 0, 0; start < len(tags) || (start == 0 && len(tags) == 0); start, number = start+s.MaximumTags, number+1 {
		chunk := NewSitemap(s.BaseURL).SetStylesheet(s.Stylesheet).Add(tags[start:min(start+s.MaximumTags, len(tags))]...)
		chunk.Renderer = s.Renderer
		xml, err := chunk.Render()
		if err != nil {
			return nil, err
		}
		files = append(files, outputFile{chunkPath(path, number), xml})
		index.AddURLs(ctx, filepath.ToSlash(chunkPath(urlPath, number)))
	}
	xml, err := index.Render()
	return append(files, outputFile{path, xml}), err
}

func chunkPath(path string, number int) string {
	ext := filepath.Ext(path)
	if ext == "" {
		return fmt.Sprintf("%s_%d.xml", path, number)
	}
	return fmt.Sprintf("%s_%d%s", strings.TrimSuffix(path, ext), number, ext)
}

// WriteToFile writes chunks before their index. Parent directories must exist.
// All documents render before writing. Filesystem failures can leave partial output.
func (s *Sitemap) WriteToFile(ctx context.Context, path string) error {
	files, err := s.files(ctx, path, filepath.Base(path), false)
	if err != nil {
		return err
	}
	return writeFiles(ctx, files, func(ctx context.Context, path string, data []byte) error { return os.WriteFile(path, data, 0644) })
}
func (s *Sitemap) WriteToDisk(ctx context.Context, disk Disk, path string) error {
	files, err := s.files(ctx, path, path, false)
	if err != nil {
		return err
	}
	return writeFiles(ctx, files, disk.Put)
}
func (i *Index) WriteToFile(ctx context.Context, path string) error {
	xml, err := i.Render()
	if err != nil {
		return err
	}
	return writeFiles(ctx, []outputFile{{path, xml}}, func(ctx context.Context, path string, data []byte) error { return os.WriteFile(path, data, 0644) })
}
func (i *Index) WriteToDisk(ctx context.Context, disk Disk, path string) error {
	xml, err := i.Render()
	if err != nil {
		return err
	}
	return writeFiles(ctx, []outputFile{{path, xml}}, disk.Put)
}
func writeFiles(ctx context.Context, files []outputFile, put func(context.Context, string, []byte) error) error {
	seen := make(map[string]bool)
	for _, file := range files {
		path, err := filepath.Abs(file.path)
		if err != nil {
			return err
		}
		if seen[path] {
			return fmt.Errorf("sitemap: output collision at %s", file.path)
		}
		seen[path] = true
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := put(ctx, file.path, []byte(file.xml)); err != nil {
			return fmt.Errorf("sitemap: write %s: %w", file.path, err)
		}
	}
	return nil
}
