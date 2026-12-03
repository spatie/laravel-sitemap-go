---
title: Filtering URLs
weight: 2
---

## Leaving out some links

If you don't want a crawled link to appear in the sitemap, return nil in the function you pass to `HasCrawled`.

```go
err := sitemap.NewGenerator("https://example.com").
    HasCrawled(func(tag *sitemap.URL, response *crawler.Response) []*sitemap.URL {
        if tag.Segment(1) == "contact" {
            return nil
        }
        return []*sitemap.URL{tag}
    }).
    WriteToFile(ctx, sitemapPath)
```

Import `github.com/spatie/crawler-go` as `crawler`. The response includes the requested URL, final redirected URL, status, headers and body. Only successful HTTP responses reach this callback. The tag uses the requested URL. Return an edited tag or several tags to customize the output. Callbacks run serially, even with concurrent requests.

Excluding a tag does not prevent the crawler from discovering links on that page.

## Preventing the crawler from crawling some pages

You can also instruct the underlying crawler to not crawl some pages by passing a function to `ShouldCrawl`.

```go
err := sitemap.NewGenerator("https://example.com").
    ShouldCrawl(func(raw string) bool {
        parsed, err := url.Parse(raw)
        return err == nil && !strings.Contains(parsed.Path, "/contact")
    }).
    WriteToFile(ctx, sitemapPath)
```

Import `net/url` and `strings` for this example. All allowed pages will be crawled except the contact page. Links present only on that page won't be discovered. The filter is combined with either the default same-host profile or your custom profile.
