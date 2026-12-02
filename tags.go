// Package sitemap creates XML sitemaps and integrates with Laravel Go.
package sitemap

import (
	"net/url"
	"strings"
	"time"
)

const (
	Always        = "always"
	Hourly        = "hourly"
	Daily         = "daily"
	Weekly        = "weekly"
	Monthly       = "monthly"
	Yearly        = "yearly"
	Never         = "never"
	Subscription  = "Subscription"
	Registration  = "Registration"
	PressRelease  = "PressRelease"
	Satire        = "Satire"
	Blog          = "Blog"
	OpEd          = "OpEd"
	Opinion       = "Opinion"
	UserGenerated = "UserGenerated"
	Web           = "web"
	Mobile        = "mobile"
	TV            = "tv"
	Yes           = "yes"
	No            = "no"
)

// URL is an editable URL tag. Nil optional values are omitted from XML.
type URL struct {
	Loc                  string
	LastModificationDate *time.Time
	ChangeFrequency      string
	Priority             *float64
	Alternates           []Alternate
	Images               []Image
	Videos               []Video
	News                 []News
}

type Alternate struct{ URL, Locale string }
type Image struct{ URL, Caption, GeoLocation, Title, License string }

// Video requires ContentLoc, PlayerLoc, or both. Render validates this constraint.
// Options, Allow and Deny accept XML local names and text, never raw XML.
type Video struct {
	ThumbnailLoc, Title, Description, ContentLoc, PlayerLoc string
	Options, Allow, Deny                                    map[string]string
	Tags                                                    []string
}

type News struct {
	Name, Language, Title string
	PublicationDate       time.Time
	Options               map[string]string
}

// Entry is a reference to a sitemap in an index.
type Entry struct {
	Loc                  string
	LastModificationDate *time.Time
}

// Sitemapable lets any application model emit zero, one or several URL tags.
type Sitemapable interface{ ToSitemapTags() []*URL }

func NewURL(loc string) *URL { return &URL{Loc: loc} }
func NewEntry(loc string, modified time.Time) *Entry {
	return &Entry{Loc: loc, LastModificationDate: &modified}
}
func (u *URL) SetLastModificationDate(t time.Time) *URL {
	u.LastModificationDate = &t
	return u
}
func (u *URL) SetChangeFrequency(f string) *URL {
	u.ChangeFrequency = f
	return u
}
func (u *URL) SetPriority(p float64) *URL {
	p = max(0, min(p, 1))
	u.Priority = &p
	return u
}
func (u *URL) AddAlternate(loc, locale string) *URL {
	u.Alternates = append(u.Alternates, Alternate{loc, locale})
	return u
}
func (u *URL) AddImage(image Image) *URL {
	u.Images = append(u.Images, image)
	return u
}
func (u *URL) AddVideo(video Video) *URL {
	u.Videos = append(u.Videos, video)
	return u
}
func (u *URL) AddNews(news News) *URL {
	u.News = append(u.News, news)
	return u
}
func (u *URL) Path() string {
	parsed, err := url.Parse(u.Loc)
	if err != nil {
		return ""
	}
	return parsed.EscapedPath()
}
func (u *URL) Segments() []string {
	return strings.FieldsFunc(u.Path(), func(r rune) bool { return r == '/' })
}

// Segment uses one-based indexing. A missing segment returns an empty string.
func (u *URL) Segment(index int) string {
	segments := u.Segments()
	if index < 1 || index > len(segments) {
		return ""
	}
	return segments[index-1]
}
