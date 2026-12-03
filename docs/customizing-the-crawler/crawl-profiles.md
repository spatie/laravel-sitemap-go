---
title: Crawl profiles
weight: 1
---

You can create a custom crawl profile by implementing the `crawler.Profile` interface and customizing the `ShouldCrawl` method for full control over what URL, domain, or subdomain should be crawled:

```go
type CustomCrawlProfile struct{}

func (CustomCrawlProfile) ShouldCrawl(raw string) bool {
    parsed, err := url.Parse(raw)
    return err == nil && parsed.Hostname() == "localhost" && parsed.Path == "/"
}
```

Pass your profile to the generator:

```go
generator := sitemap.NewGenerator("http://localhost").
    CrawlProfile(CustomCrawlProfile{})
```

Or register it for the application:

```go
pkg := sitemap.New(func(cfg *sitemap.Config) {
    cfg.ConfigureCrawler = func(c *crawler.Config) {
        c.Profile = CustomCrawlProfile{}
    }
})
```

Import `net/url` for URL parsing and `github.com/spatie/crawler-go` as `crawler` for configuration. `crawler.ProfileFunc` adapts a function. The default profile accepts the seed's hostname, ignoring ports, and excludes other hosts. Replacing it allows you to change that scope. `ShouldCrawl` still applies to custom profiles in Go, unlike PHP profiles without a callback method. Robots rules apply independently of the profile.
