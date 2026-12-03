package sitemap_test

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spatie/laravel-sitemap-go"
)

func mustRender(t *testing.T, document interface{ Render() (string, error) }) string {
	t.Helper()
	value, err := document.Render()
	if err != nil {
		t.Fatal(err)
	}
	decoder := xml.NewDecoder(strings.NewReader(value))
	for {
		_, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("invalid XML: %v\n%s", err, value)
		}
	}
	return value
}

type post struct{ Slug string }

func (p post) ToSitemapTags() []*sitemap.URL {
	return []*sitemap.URL{sitemap.NewURL("/blog/" + p.Slug), sitemap.NewURL("/nl/blog/" + p.Slug)}
}

func TestManualSitemapAndCustomModels(t *testing.T) {
	s := sitemap.NewSitemap("https://example.com/base").
		AddURLs("/zoo", " ", "/BANANA").Add(sitemap.NewURL("/zoo").SetPriority(0.9)).
		AddModels(post{Slug: "first"}, post{Slug: "second"}).Sort()
	want := []string{"/BANANA", "/blog/first", "/blog/second", "/nl/blog/first", "/nl/blog/second", "/zoo"}
	var got []string
	for _, tag := range s.Tags() {
		got = append(got, tag.Loc)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tags %v, want %v", got, want)
	}
	if s.GetURL("/zoo").Priority != nil || s.GetURL("/missing") != nil || !s.HasURL("/blog/second") {
		t.Fatal("lookup or first-tag-wins failed")
	}
	xml := mustRender(t, s)
	if strings.Count(xml, "<url>") != 6 || !strings.Contains(xml, "https://example.com/base/blog/first") {
		t.Fatal(xml)
	}
	s.GetURL("/BANANA").Loc = "/zoo"
	if strings.Count(mustRender(t, s), "<url>") != 5 {
		t.Fatal("mutating tags must not produce duplicate URLs")
	}
}

func TestMetadataEscapingNamespacesAndBoundaries(t *testing.T) {
	modified := time.Date(2025, 3, 4, 11, 12, 13, 0, time.FixedZone("offset", 90*60))
	var keywords []string
	for n := 0; n < 34; n++ {
		keywords = append(keywords, fmt.Sprintf("tag-%02d", n))
	}
	u := sitemap.NewURL("/a%2Fb//c?x=1&y=2").SetPriority(0).SetLastModificationDate(modified).SetChangeFrequency(sitemap.Yearly).
		AddAlternate("/nl?a=1&b=2", `nl"&`).
		AddImage(sitemap.Image{URL: "/home.jpg", Caption: "A < B & C", GeoLocation: "Gent", Title: "Home", License: "https://example.com/license"}).
		AddVideo(sitemap.Video{ThumbnailLoc: "https://example.com/thumb.jpg", Title: "Video", Description: "<description>", ContentLoc: "https://example.com/video.mp4", PlayerLoc: "https://example.com/player", Options: map[string]string{"family_friendly": sitemap.Yes}, Allow: map[string]string{"platform": sitemap.Mobile}, Deny: map[string]string{"restriction": "CA"}, Tags: keywords}).
		AddNews(sitemap.News{Name: "Publication & friends", Language: "en", Title: "An article", PublicationDate: modified, Options: map[string]string{"access": sitemap.Subscription, "genres": sitemap.Blog + ", " + sitemap.Opinion}})
	if u.Path() != "/a%2Fb//c" || u.Segment(1) != "a%2Fb" || u.Segment(2) != "c" || u.Segment(0) != "" || u.Segment(3) != "" {
		t.Fatal(u.Segments())
	}
	xml := mustRender(t, sitemap.NewSitemap("https://example.com").SetStylesheet(`/style.xsl?a=1&b="2"`).Add(u))
	for _, want := range []string{"<priority>0.0</priority>", "2025-03-04T11:12:13+01:30", "A &lt; B &amp; C", `relationship="allow">mobile`, `relationship="deny">CA`, "<news:access>Subscription</news:access>", "<video:tag>tag-31</video:tag>", "https://example.com/home.jpg", "xml-stylesheet"} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %q\n%s", want, xml)
		}
	}
	if strings.Contains(xml, "tag-32") {
		t.Fatal("video tags not capped at 32")
	}
	for _, test := range []struct{ priority, want float64 }{{-0.5, 0}, {1.3, 1}, {0.7, 0.7}} {
		if got := *sitemap.NewURL("/").SetPriority(test.priority).Priority; got != test.want {
			t.Errorf("priority %v", got)
		}
	}
}

func TestRenderingRejectsMalformedInputs(t *testing.T) {
	for name, tag := range map[string]*sitemap.URL{
		"control":          sitemap.NewURL("/\x00"),
		"invalid UTF8":     sitemap.NewURL("/\xff"),
		"NaN":              sitemap.NewURL("/").SetPriority(math.NaN()),
		"infinity":         {Loc: "/", Priority: new(math.Inf(1))},
		"video location":   sitemap.NewURL("/").AddVideo(sitemap.Video{Title: "Invalid"}),
		"option injection": sitemap.NewURL("/").AddNews(sitemap.News{Options: map[string]string{"title><injected": "x"}}),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := sitemap.NewSitemap("https://example.com").Add(tag).Render(); err == nil {
				t.Fatal("expected render error")
			}
		})
	}
	for _, base := range []string{"", "ftp://example.com", "https://user:pass@example.com", "https://example.com?x=1", "https://example.com/#anchor", "https://%xx"} {
		if _, err := sitemap.NewSitemap(base).Render(); err == nil {
			t.Errorf("accepted invalid base %q", base)
		}
	}
}

func TestSplittingOnlyOnWriteAndOnlyOverLimit(t *testing.T) {
	for _, count := range []int{0, 2, 3, 5} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			s := sitemap.NewSitemap("https://example.com").MaxTagsPerSitemap(2).SetStylesheet("/style.xsl")
			for n := 0; n < count; n++ {
				s.AddURLs(fmt.Sprintf("/page-%d", n))
			}
			if strings.Contains(mustRender(t, s), "<sitemapindex") {
				t.Fatal("render split document")
			}
			path := filepath.Join(t.TempDir(), "sitemap.xml")
			if err := s.WriteToFile(t.Context(), path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if count <= 2 {
				if strings.Contains(string(data), "<sitemapindex") {
					t.Fatal(string(data))
				}
				return
			}
			index := string(data)
			for chunk := 0; chunk < (count+1)/2; chunk++ {
				name := fmt.Sprintf("sitemap_%d.xml", chunk)
				if !strings.Contains(index, "https://example.com/"+name) {
					t.Fatal(index)
				}
				data, err := os.ReadFile(filepath.Join(filepath.Dir(path), name))
				if err != nil {
					t.Fatal(err)
				}
				want := min(2, count-chunk*2)
				if strings.Count(string(data), "<url>") != want || !strings.Contains(string(data), "xml-stylesheet") {
					t.Fatal(string(data))
				}
				for n := chunk * 2; n < chunk*2+want; n++ {
					if !strings.Contains(string(data), fmt.Sprintf("/page-%d</loc>", n)) {
						t.Fatal(string(data))
					}
				}
			}
		})
	}
}

type failingDisk struct{ err error }

func (d failingDisk) Put(context.Context, string, []byte) error { return d.err }

func TestOutputErrorsAndCancellation(t *testing.T) {
	s := sitemap.NewSitemap("https://example.com").AddURLs("/")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	path := filepath.Join(t.TempDir(), "sitemap.xml")
	if err := s.WriteToFile(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("cancelled write created a file")
	}
	sentinel := errors.New("storage unavailable")
	if err := s.WriteToDisk(t.Context(), failingDisk{sentinel}, "sitemap.xml"); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if err := s.WriteToFile(t.Context(), filepath.Join(t.TempDir(), "missing", "sitemap.xml")); err == nil {
		t.Fatal("expected missing parent error")
	}
	if err := s.MaxTagsPerSitemap(-1).WriteToFile(t.Context(), path); err == nil {
		t.Fatal("accepted negative limit")
	}
	s.MaxTagsPerSitemap(1).Add(sitemap.NewURL("/bad\x00"))
	if err := s.WriteToFile(t.Context(), path); err == nil {
		t.Fatal("expected validation error")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "sitemap_0.xml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("render failure wrote partial output")
	}
}

func TestIndexPreservesDuplicatesAndExplicitDates(t *testing.T) {
	modified := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	i := sitemap.NewIndex("https://example.com").SetStylesheet("/index.xsl").Add(sitemap.NewEntry("/one.xml", modified), &sitemap.Entry{Loc: "/one.xml"})
	xml := mustRender(t, i)
	if !i.HasSitemap("/one.xml") || i.GetSitemap("/absent") != nil || strings.Count(xml, "<sitemap>") != 2 || strings.Count(xml, "<lastmod>") != 1 || !strings.Contains(xml, "2024-01-02T03:04:05Z") {
		t.Fatal(xml)
	}
}

func ExampleSitemap() {
	s := sitemap.NewSitemap("https://example.com").AddURLs("/home", "/contact", "/home").Sort()
	for _, tag := range s.Tags() {
		fmt.Println(tag.Loc)
	}
	// Output:
	// /contact
	// /home
}
