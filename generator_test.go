package sitemap_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spatie/crawler-go"
	"github.com/spatie/laravel-sitemap-go"
)

func crawlSite(t *testing.T) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "User-agent: *\nDisallow: /private\n")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<a href="/blog/one">one</a><a href="/blog/two">two</a><a href="/private">private</a><a href="/skip">skip</a><a href="/missing">missing</a><a href="/redirect">redirect</a>`)
		case "/blog/one":
			fmt.Fprint(w, `<a href="/child">child</a>`)
		case "/missing":
			http.NotFound(w, r)
		case "/redirect":
			w.Header().Set("Location", "/blog/two")
			w.WriteHeader(http.StatusFound)
		default:
			fmt.Fprint(w, "<p>page</p>")
		}
	}))
	t.Cleanup(server.Close)
	return server, func() []string { mu.Lock(); defer mu.Unlock(); return slices.Clone(requests) }
}

func TestGeneratorCrawlsFiltersAndStartsFresh(t *testing.T) {
	server, requests := crawlSite(t)
	observed := 0
	g := sitemap.NewGenerator(server.URL).SetConcurrency(1).MaxTagsPerSitemap(1).
		ShouldCrawl(func(url string) bool { return !strings.HasSuffix(url, "/skip") }).
		HasCrawled(func(tag *sitemap.URL, response *crawler.Response) []*sitemap.URL {
			if !response.IsSuccessful() {
				t.Fatal("unsuccessful response passed to callback")
			}
			if tag.Path() == "/blog/one" {
				return nil
			}
			return []*sitemap.URL{tag.SetPriority(0.7)}
		}).ConfigureCrawler(func(cfg *crawler.Config) {
		cfg.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(*crawler.Response, crawler.Progress) { observed++ }}}
	})
	for range 2 {
		document, err := g.GetSitemap(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		for _, tag := range document.Sort().Tags() {
			paths = append(paths, tag.Path())
		}
		// Redirects use the requested URL, matching Crawler's observer contract.
		want := []string{"/", "/blog/two", "/child", "/redirect"}
		if !reflect.DeepEqual(paths, want) {
			t.Fatalf("paths %v, want %v", paths, want)
		}
		if strings.Count(mustRender(t, document), "<priority>0.7</priority>") != len(want) {
			t.Fatal("metadata hook was lost")
		}
	}
	if observed == 0 {
		t.Fatal("custom observer was lost")
	}
	if slices.Contains(requests(), "/private") || slices.Contains(requests(), "/skip") {
		t.Fatal(requests())
	}
	if !slices.Contains(requests(), "/child") {
		t.Fatal("tag filtering stopped link discovery")
	}
	limited, err := sitemap.NewGenerator(server.URL).SetMaximumCrawlCount(1).GetSitemap(t.Context())
	if err != nil || len(limited.Tags()) != 1 {
		t.Fatalf("limit: %v %v", limited, err)
	}
	zero, err := sitemap.NewGenerator(server.URL).SetMaximumCrawlCount(0).GetSitemap(t.Context())
	if err != nil || len(zero.Tags()) != 0 {
		t.Fatalf("zero limit: %v %v", zero, err)
	}
}

func TestGeneratorCustomProfileRendererAndCancellation(t *testing.T) {
	server, _ := crawlSite(t)
	profile := crawler.ProfileFunc(func(raw string) bool { return !strings.HasSuffix(raw, "/blog/one") })
	g := sitemap.NewGenerator(server.URL).CrawlProfile(profile).
		ConfigureCrawler(func(cfg *crawler.Config) {
			cfg.Renderer = crawler.RendererFunc(func(ctx context.Context, raw string) ([]byte, error) {
				return []byte(`<a href="/rendered">rendered</a><a href="/blog/one">excluded</a>`), nil
			})
			cfg.MaxDepth = 1
		})
	document, err := g.GetSitemap(t.Context())
	if err != nil || !document.HasURL(server.URL+"/rendered") || document.HasURL(server.URL+"/blog/one") {
		t.Fatalf("rendering/profile: %v %v", document, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := g.GetSitemap(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, g := range []*sitemap.Generator{sitemap.NewGenerator("/relative"), sitemap.NewGenerator("http://%"), sitemap.NewGenerator(server.URL).SetConcurrency(0), sitemap.NewGenerator(server.URL).SetMaximumCrawlCount(-1), sitemap.NewGenerator(server.URL).MaxTagsPerSitemap(-1)} {
		if _, err := g.GetSitemap(t.Context()); err == nil {
			t.Fatal("invalid configuration accepted")
		}
	}
	blocking := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer blocking.Close()
	ctx, cancel = context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := sitemap.NewGenerator(blocking.URL).ConfigureCrawler(func(cfg *crawler.Config) { cfg.IgnoreRobots = true }).GetSitemap(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestGeneratorGroupedAndSplitFiles(t *testing.T) {
	server, _ := crawlSite(t)
	public := t.TempDir()
	maps := filepath.Join(public, "maps")
	if err := os.Mkdir(maps, 0755); err != nil {
		t.Fatal(err)
	}
	g := sitemap.NewGenerator(server.URL).SetMaximumCrawlCount(1).PublicDirectory(public).
		HasCrawled(func(*sitemap.URL, *crawler.Response) []*sitemap.URL {
			return []*sitemap.URL{sitemap.NewURL("/blog/a"), sitemap.NewURL("/blog/b"), sitemap.NewURL("/blog/c"), sitemap.NewURL("/page"), sitemap.NewURL("/omit")}
		}).
		MaxTagsPerSitemap(2).SitemapIndexPath(filepath.Join(public, "index.xml"))
	err := g.WriteGroupedToFile(t.Context(), func(tag *sitemap.URL) string {
		if tag.Path() == "/omit" {
			return ""
		}
		if strings.HasPrefix(tag.Path(), "/blog/") {
			return filepath.Join(maps, "blog.xml")
		}
		return filepath.Join(public, "pages.xml")
	})
	if err != nil {
		t.Fatal(err)
	}
	for path, count := range map[string]int{"maps/blog_0.xml": 2, "maps/blog_1.xml": 1, "pages.xml": 1} {
		data, err := os.ReadFile(filepath.Join(public, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(data), "<url>") != count || strings.Contains(string(data), "/omit</loc>") {
			t.Fatal(string(data))
		}
	}
	data, err := os.ReadFile(filepath.Join(public, "index.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/maps/blog_0.xml", "/maps/blog_1.xml", "/pages.xml"} {
		if !strings.Contains(string(data), server.URL+path+"</loc>") {
			t.Fatal(string(data))
		}
	}
	if err := g.WriteToFile(t.Context(), filepath.Join(public, "all.xml")); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(public, "all.xml"))
	if err != nil || strings.Count(string(data), "<sitemap>") != 3 {
		t.Fatalf("split: %s %v", data, err)
	}
	// No output may be changed if the index collides with a group or chunk.
	before := string(data)
	g.SitemapIndexPath(filepath.Join(public, "all.xml"))
	err = g.WriteGroupedToFile(t.Context(), func(*sitemap.URL) string { return filepath.Join(public, "all.xml") })
	// Five tags split into chunks, so the base group path is free for an index.
	if err != nil {
		t.Fatal(err)
	}
	g.MaxTagsPerSitemap(0)
	err = g.WriteGroupedToFile(t.Context(), func(*sitemap.URL) string { return filepath.Join(public, "all.xml") })
	if err == nil || !strings.Contains(err.Error(), "collision") {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(public, "all.xml"))
	if string(data) != before {
		t.Fatal("collision changed existing output")
	}
}

func TestGeneratorApplicationOverrides(t *testing.T) {
	server, _ := crawlSite(t)
	client := newApp(t, sitemap.New(func(cfg *sitemap.Config) {
		cfg.BaseURL = "https://output.example"
		cfg.Renderer = customRenderer{}
		cfg.ConfigureCrawler = func(c *crawler.Config) { c.Limit = 1 }
	}))
	document, err := sitemap.From(client.Context()).Generator(server.URL).GetSitemap(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(document.Tags()) != 1 || document.BaseURL != "https://output.example" || !strings.Contains(mustRender(t, document), `custom="replacement"`) {
		t.Fatal(document)
	}
}

func TestGeneratorDefaultScopeCanBeReplaced(t *testing.T) {
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<p>external page</p>")
	}))
	defer external.Close()
	externalURL := strings.Replace(external.URL, "127.0.0.1", "localhost", 1) + "/external"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<a href="%s">external</a>`, externalURL)
	}))
	defer server.Close()
	g := sitemap.NewGenerator(server.URL)
	document, err := g.GetSitemap(t.Context())
	if err != nil || len(document.Tags()) != 1 {
		t.Fatalf("default scope: %v %v", document, err)
	}
	document, err = g.CrawlProfile(crawler.AllURLs{}).GetSitemap(t.Context())
	if err != nil || !document.HasURL(externalURL) {
		t.Fatalf("custom scope: %v %v", document, err)
	}
}

func TestGeneratorEmptyAndSingleChunkIndexes(t *testing.T) {
	server, _ := crawlSite(t)
	for _, count := range []int{0, 1} {
		public := t.TempDir()
		g := sitemap.NewGenerator(server.URL).SetMaximumCrawlCount(count).MaxTagsPerSitemap(1).PublicDirectory(public)
		path := filepath.Join(public, "sitemap.xml")
		if err := g.WriteToFile(t.Context(), path); err != nil {
			t.Fatal(err)
		}
		index, err := os.ReadFile(path)
		if err != nil || strings.Count(string(index), "<sitemap>") != 1 || !strings.Contains(string(index), server.URL+"/sitemap_0.xml</loc>") {
			t.Fatalf("index: %s %v", index, err)
		}
		chunk, err := os.ReadFile(filepath.Join(public, "sitemap_0.xml"))
		if err != nil || strings.Count(string(chunk), "<url>") != count {
			t.Fatalf("chunk: %s %v", chunk, err)
		}
	}
}
