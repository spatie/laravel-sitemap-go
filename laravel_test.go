package sitemap_test

import (
	"strings"
	"testing"
	"time"

	"github.com/spatie/laravel-sitemap-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func newApp(t testing.TB, pkg laravel.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/sitemap.xml", func(r *web.Request) *web.Response {
				return sitemap.From(r).Sitemap().AddURLs("/one", "/two").Response()
			})
			route.Get("/index.xml", func(r *web.Request) *web.Response {
				return sitemap.From(r).Index().AddURLs(r, "/sitemap.xml").Response()
			})
		}},
	}, options...)
}

func TestApplicationDefaultsOverridesAndIsolatedRegistration(t *testing.T) {
	pkg := sitemap.New()
	first := newApp(t, pkg, laraveltest.Env(map[string]string{"APP_URL": "https://first.example"}))
	second := newApp(t, pkg, laraveltest.Env(map[string]string{"SITEMAP_BASE_URL": "https://second.example"}))
	first.Get("/sitemap.xml").AssertOK().AssertHeader("Content-Type", "text/xml").AssertSee("https://first.example/one")
	second.Get("/sitemap.xml").AssertOK().AssertSee("https://second.example/two")
	third := newApp(t, sitemap.New(func(cfg *sitemap.Config) { cfg.BaseURL = "https://override.example" }), laraveltest.Env(map[string]string{"SITEMAP_BASE_URL": "https://environment.example"}))
	third.Get("/sitemap.xml").AssertOK().AssertSee("https://override.example/one")
	if len(sitemap.From(first.Context()).Sitemap().Tags()) != 0 {
		t.Fatal("service reused mutable document")
	}
}

type customRenderer struct{ sitemap.XMLRenderer }

func (customRenderer) RenderSitemap(s *sitemap.Sitemap) (string, error) {
	xml, err := (sitemap.XMLRenderer{}).RenderSitemap(s)
	return strings.Replace(xml, "<urlset ", "<urlset custom=\"replacement\" ", 1), err
}
func TestCustomRendererIsUsedByHTTPAndSplitStorage(t *testing.T) {
	client := newApp(t, sitemap.New(func(cfg *sitemap.Config) { cfg.Renderer = customRenderer{} }), laraveltest.FakeDisk("public"))
	client.Get("/sitemap.xml").AssertOK().AssertSee(`custom="replacement"`)
	ctx := client.Context()
	s := sitemap.From(ctx).Sitemap().MaxTagsPerSitemap(1).AddURLs("/first", "/second", "/third")
	if err := s.WriteToDisk(ctx, storage.Use("public"), "maps/site.xml"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"maps/site.xml", "maps/site_0.xml", "maps/site_1.xml", "maps/site_2.xml"} {
		client.Disk("public").AssertExists(path)
	}
	data, err := storage.Use("public").Get(ctx, "maps/site_2.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `custom="replacement"`) || !strings.Contains(string(data), "/third</loc>") {
		t.Fatal(string(data))
	}
	index, err := storage.Use("public").Get(ctx, "maps/site.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "/maps/site_2.xml</loc>") {
		t.Fatal(string(index))
	}
	if err := sitemap.From(ctx).Index().AddURLs(ctx, "/one.xml").WriteToDisk(ctx, storage.Use("public"), "index.xml"); err != nil {
		t.Fatal(err)
	}
	client.Disk("public").AssertExists("index.xml")
}

func TestIndexAndSplitFilesUseApplicationClock(t *testing.T) {
	client := newApp(t, sitemap.New(), laraveltest.FakeDisk("public"))
	frozen := time.Date(2020, 4, 5, 6, 7, 8, 0, time.UTC)
	client.TravelTo(frozen)
	client.Get("/index.xml").AssertOK().AssertSee("2020-04-05T06:07:08Z")
	ctx := client.Context()
	s := sitemap.From(ctx).Sitemap().MaxTagsPerSitemap(1).AddURLs("/one", "/two")
	if err := s.WriteToDisk(ctx, storage.Use("public"), "split.xml"); err != nil {
		t.Fatal(err)
	}
	data, err := storage.Use("public").Get(ctx, "split.xml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "2020-04-05T06:07:08Z") != 2 {
		t.Fatal(string(data))
	}
}
