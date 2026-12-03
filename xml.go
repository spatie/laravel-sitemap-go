package sitemap

import (
	"encoding/xml"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// XMLRenderer writes sitemap protocol XML with image, video, news and XHTML extensions.
type XMLRenderer struct{}

func validateBase(base string) error {
	u, err := url.Parse(base)
	if err != nil {
		return fmt.Errorf("sitemap: base URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") {
		return fmt.Errorf("sitemap: base URL must be an HTTP(S) URL without credentials, query or fragment")
	}
	return nil
}
func absolute(base, loc string) string {
	if strings.HasPrefix(loc, "http://") || strings.HasPrefix(loc, "https://") || strings.HasPrefix(loc, "//") {
		return loc
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(loc, "/")
}

type xmlWriter struct {
	strings.Builder
	err error
}

func (w *xmlWriter) escaped(value string) string {
	if !utf8.ValidString(value) {
		w.err = fmt.Errorf("sitemap: invalid UTF-8")
		return ""
	}
	for _, r := range value {
		if !(r == 9 || r == 10 || r == 13 || r >= 0x20 && r <= 0xd7ff || r >= 0xe000 && r <= 0xfffd || r >= 0x10000 && r <= 0x10ffff) {
			w.err = fmt.Errorf("sitemap: forbidden XML character %U", r)
			return ""
		}
	}
	var b strings.Builder
	if err := xml.EscapeText(&b, []byte(value)); err != nil {
		w.err = err
	}
	return b.String()
}
func (w *xmlWriter) element(name, value string) {
	w.WriteString("<" + name + ">" + w.escaped(value) + "</" + name + ">\n")
}
func (w *xmlWriter) optional(name, value string) {
	if value != "" {
		w.element(name, value)
	}
}
func (w *xmlWriter) date(name string, t *time.Time) {
	if t != nil {
		w.element(name, t.Format(time.RFC3339))
	}
}
func (w *xmlWriter) declaration(stylesheet string) {
	w.WriteString(xml.Header)
	if stylesheet != "" {
		w.WriteString("<?xml-stylesheet type=\"text/xsl\" href=\"" + w.escaped(stylesheet) + "\"?>\n")
	}
}

var optionName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

func (w *xmlWriter) options(prefix string, options map[string]string, relationship string) {
	keys := make([]string, 0, len(options))
	for key := range options {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if !optionName.MatchString(key) {
			w.err = fmt.Errorf("sitemap: invalid XML option name %q", key)
			continue
		}
		name := prefix + ":" + key
		if relationship == "" {
			w.element(name, options[key])
			continue
		}
		w.WriteString("<" + name + " relationship=\"" + relationship + "\">" + w.escaped(options[key]) + "</" + name + ">\n")
	}
}
func (XMLRenderer) RenderSitemap(s *Sitemap) (string, error) {
	if err := validateBase(s.BaseURL); err != nil {
		return "", err
	}
	var w xmlWriter
	w.declaration(s.Stylesheet)
	w.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1" xmlns:video="http://www.google.com/schemas/sitemap-video/1.1" xmlns:news="http://www.google.com/schemas/sitemap-news/0.9">` + "\n")
	for _, tag := range s.Tags() {
		w.WriteString("<url>\n")
		w.element("loc", absolute(s.BaseURL, tag.Loc))
		for _, a := range tag.Alternates {
			w.WriteString(`<xhtml:link rel="alternate" hreflang="` + w.escaped(a.Locale) + `" href="` + w.escaped(absolute(s.BaseURL, a.URL)) + `" />` + "\n")
		}
		w.date("lastmod", tag.LastModificationDate)
		w.optional("changefreq", tag.ChangeFrequency)
		if tag.Priority != nil {
			p := *tag.Priority
			if math.IsNaN(p) || math.IsInf(p, 0) {
				return "", fmt.Errorf("sitemap: priority must be finite")
			}
			w.element("priority", strconv.FormatFloat(max(0, min(p, 1)), 'f', 1, 64))
		}
		for _, image := range tag.Images {
			w.WriteString("<image:image>\n")
			if image.URL != "" {
				w.element("image:loc", absolute(s.BaseURL, image.URL))
			}
			w.optional("image:caption", image.Caption)
			w.optional("image:geo_location", image.GeoLocation)
			w.optional("image:title", image.Title)
			w.optional("image:license", image.License)
			w.WriteString("</image:image>\n")
		}
		for _, video := range tag.Videos {
			if video.ContentLoc == "" && video.PlayerLoc == "" {
				return "", fmt.Errorf("sitemap: video requires a content or player location")
			}
			w.WriteString("<video:video>\n")
			w.element("video:thumbnail_loc", video.ThumbnailLoc)
			w.element("video:title", video.Title)
			w.element("video:description", video.Description)
			w.optional("video:content_loc", video.ContentLoc)
			w.optional("video:player_loc", video.PlayerLoc)
			w.options("video", video.Options, "")
			w.options("video", video.Allow, "allow")
			w.options("video", video.Deny, "deny")
			for _, tag := range video.Tags[:min(32, len(video.Tags))] {
				w.element("video:tag", tag)
			}
			w.WriteString("</video:video>\n")
		}
		for _, news := range tag.News {
			w.WriteString("<news:news>\n<news:publication>\n")
			w.element("news:name", news.Name)
			w.element("news:language", news.Language)
			w.WriteString("</news:publication>\n")
			w.element("news:title", news.Title)
			w.date("news:publication_date", &news.PublicationDate)
			w.options("news", news.Options, "")
			w.WriteString("</news:news>\n")
		}
		w.WriteString("</url>\n")
	}
	w.WriteString("</urlset>\n")
	if w.err != nil {
		return "", w.err
	}
	return w.String(), nil
}
func (XMLRenderer) RenderIndex(i *Index) (string, error) {
	if err := validateBase(i.BaseURL); err != nil {
		return "", err
	}
	var w xmlWriter
	w.declaration(i.Stylesheet)
	w.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, tag := range i.Tags() {
		if tag == nil {
			continue
		}
		w.WriteString("<sitemap>\n")
		if tag.Loc != "" {
			w.element("loc", absolute(i.BaseURL, tag.Loc))
		}
		w.date("lastmod", tag.LastModificationDate)
		w.WriteString("</sitemap>\n")
	}
	w.WriteString("</sitemapindex>\n")
	if w.err != nil {
		return "", w.err
	}
	return w.String(), nil
}
