package sitemap

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spatie/crawler-go"
)

// Generator crawls successful pages into a fresh sitemap on each execution.
// Configure it before use. Concurrent use of one generator is not supported.
type Generator struct {
	seed              string
	config            Config
	concurrency       int
	maximumCrawlCount *int
	maximumTags       int
	indexPath         string
	profile           crawler.Profile
	shouldCrawl       func(string) bool
	hasCrawled        func(*URL, *crawler.Response) []*URL
	configure         []func(*crawler.Config)
}

// NewGenerator creates a same-host crawler with ten concurrent requests.
// The seed and settings are validated by GetSitemap before any requests.
func NewGenerator(seed string) *Generator {
	document := NewSitemap("")
	return &Generator{
		seed:        seed,
		config:      Config{PublicDirectory: "public", Renderer: document.Renderer, Clock: document.Clock},
		concurrency: 10,
	}
}

func (g *Generator) SetURL(seed string) *Generator             { g.seed = seed; return g }
func (g *Generator) SetConcurrency(concurrency int) *Generator { g.concurrency = concurrency; return g }
func (g *Generator) SetMaximumCrawlCount(maximum int) *Generator {
	g.maximumCrawlCount = &maximum
	return g
}
func (g *Generator) MaxTagsPerSitemap(maximum int) *Generator { g.maximumTags = maximum; return g }
func (g *Generator) SitemapIndexPath(path string) *Generator  { g.indexPath = path; return g }
func (g *Generator) PublicDirectory(path string) *Generator {
	g.config.PublicDirectory = path
	return g
}
func (g *Generator) CrawlProfile(profile crawler.Profile) *Generator { g.profile = profile; return g }
func (g *Generator) ShouldCrawl(filter func(string) bool) *Generator {
	g.shouldCrawl = filter
	return g
}

// HasCrawled can edit, exclude (nil), or expand each successful page into URL tags.
// Callbacks run serially. Excluding a tag does not stop link discovery on its page.
func (g *Generator) HasCrawled(callback func(*URL, *crawler.Response) []*URL) *Generator {
	g.hasCrawled = callback
	return g
}

// ConfigureCrawler applies callbacks after application and generator defaults.
// The sitemap collector is appended afterward, preserving configured observers.
func (g *Generator) ConfigureCrawler(configure ...func(*crawler.Config)) *Generator {
	g.configure = append(g.configure, configure...)
	return g
}

// GetSitemap returns all accepted tags, not just the first split chunk.
// Per-page failures are omitted. Terminal crawl errors and cancellation are returned.
func (g *Generator) GetSitemap(ctx context.Context) (*Sitemap, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	seed, err := url.Parse(g.seed)
	if err != nil {
		return nil, fmt.Errorf("sitemap: crawl seed: %w", err)
	}
	if (seed.Scheme != "http" && seed.Scheme != "https") || seed.Hostname() == "" || seed.User != nil {
		return nil, fmt.Errorf("sitemap: crawl seed must be an absolute HTTP(S) URL without credentials")
	}
	if g.maximumTags < 0 || g.maximumCrawlCount != nil && *g.maximumCrawlCount < 0 {
		return nil, fmt.Errorf("sitemap: tag and crawl limits cannot be negative")
	}
	base := g.config.BaseURL
	if base == "" {
		base = seed.Scheme + "://" + seed.Host
	}
	if err := validateBase(base); err != nil {
		return nil, err
	}
	document := NewSitemap(base).MaxTagsPerSitemap(g.maximumTags)
	document.Renderer = g.config.Renderer
	document.Clock = g.config.Clock
	c, err := crawler.New(g.seed, func(cfg *crawler.Config) {
		cfg.Concurrency = g.concurrency
		cfg.Profile = crawler.InternalURLs{BaseURL: g.seed}
		if g.profile != nil {
			cfg.Profile = g.profile
		}
		if g.maximumCrawlCount != nil {
			cfg.Limit = *g.maximumCrawlCount
		}
		if g.config.ConfigureCrawler != nil {
			g.config.ConfigureCrawler(cfg)
		}
		for _, configure := range g.configure {
			configure(cfg)
		}
		if g.shouldCrawl != nil && cfg.Profile != nil {
			profile := cfg.Profile
			cfg.Profile = crawler.ProfileFunc(func(url string) bool { return profile.ShouldCrawl(url) && g.shouldCrawl(url) })
		}
		cfg.Observers = append(slices.Clone(cfg.Observers), crawler.Callbacks{OnCrawled: func(response *crawler.Response, _ crawler.Progress) {
			if !response.IsSuccessful() {
				return
			}
			tag := NewURL(response.URL)
			if g.hasCrawled != nil {
				document.Add(g.hasCrawled(tag, response)...)
				return
			}
			document.Add(tag)
		}})
	})
	if err != nil {
		return nil, fmt.Errorf("sitemap: configure crawler: %w", err)
	}
	if _, err = c.Start(ctx); err != nil {
		return nil, fmt.Errorf("sitemap: crawl: %w", err)
	}
	return document, nil
}

// WriteToFile always writes an index when count-based splitting is enabled.
func (g *Generator) WriteToFile(ctx context.Context, path string) error {
	document, err := g.GetSitemap(ctx)
	if err != nil {
		return err
	}
	urlPath, err := g.urlPath(path)
	if err != nil {
		return err
	}
	files, err := document.files(ctx, path, urlPath, true)
	if err != nil {
		return err
	}
	return writeFiles(ctx, files, func(_ context.Context, path string, data []byte) error { return os.WriteFile(path, data, 0644) })
}

// WriteGroupedToFile groups tags by application-selected paths. An empty path
// excludes a tag. Colliding group, chunk and index paths fail before writing.
func (g *Generator) WriteGroupedToFile(ctx context.Context, determinePath func(*URL) string) error {
	document, err := g.GetSitemap(ctx)
	if err != nil {
		return err
	}
	groups := make(map[string][]*URL)
	var paths []string
	for _, tag := range document.Tags() {
		path := determinePath(tag)
		if path == "" {
			continue
		}
		if _, exists := groups[path]; !exists {
			paths = append(paths, path)
		}
		groups[path] = append(groups[path], tag)
	}
	slices.Sort(paths)
	index := NewIndex(document.BaseURL)
	index.Renderer = document.Renderer
	index.Clock = document.Clock
	var files []outputFile
	for _, path := range paths {
		tags := groups[path]
		maximum := len(tags)
		if g.maximumTags > 0 {
			maximum = g.maximumTags
		}
		for start, number := 0, 0; start < len(tags); start, number = start+maximum, number+1 {
			outputPath := path
			if len(tags) > maximum {
				outputPath = chunkPath(path, number)
			}
			chunk := NewSitemap(document.BaseURL).Add(tags[start:min(start+maximum, len(tags))]...)
			chunk.Renderer = document.Renderer
			xml, err := chunk.Render()
			if err != nil {
				return err
			}
			files = append(files, outputFile{outputPath, xml})
			if g.indexPath != "" {
				urlPath, err := g.urlPath(outputPath)
				if err != nil {
					return err
				}
				index.AddURLs(ctx, urlPath)
			}
		}
	}
	if g.indexPath != "" {
		xml, err := index.Render()
		if err != nil {
			return err
		}
		files = append(files, outputFile{g.indexPath, xml})
	}
	return writeFiles(ctx, files, func(_ context.Context, path string, data []byte) error { return os.WriteFile(path, data, 0644) })
}

func (g *Generator) urlPath(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	public, err := filepath.Abs(g.config.PublicDirectory)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(public, absolutePath)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		relative = filepath.Base(path)
	}
	return "/" + filepath.ToSlash(relative), nil
}
