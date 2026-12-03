---
title: Manually creating a sitemap
weight: 2
---

You can create a sitemap entirely by hand, without crawling:

```go
func writeSitemap(ctx context.Context, path string) error {
    document := sitemap.NewSitemap("https://example.com").
        AddURLs("/page1", "/page2").
        Add(sitemap.NewURL("/page3").
            SetLastModificationDate(time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC)))
    return document.WriteToFile(ctx, path)
}
```

You can check if the sitemap contains a specific URL and retrieve it:

```go
exists := document.HasURL("/page2")
tag := document.GetURL("/page2")
```

`GetURL` returns nil when the URL is not in the sitemap. Relative URLs use the base URL passed to `NewSitemap`.
