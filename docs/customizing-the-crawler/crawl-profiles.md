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

Import `net/url` for URL parsing and `github.com/spatie/crawler-go` as `crawler` for configuration. Unlike PHP, `ShouldCrawl` also works with every custom profile in Go.
