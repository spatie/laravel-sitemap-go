---
title: Manually creating a sitemap
weight: 2
---

You can create a sitemap entirely by hand, without crawling:

```go
document := sitemap.NewSitemap("https://example.com").
    AddURLs("/page1", "/page2").
    Add(sitemap.NewURL("/page3").
        SetLastModificationDate(time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC)))
err := document.WriteToFile(ctx, sitemapPath)
```

You can check if the sitemap contains a specific URL and retrieve it:

```go
exists := document.HasURL("/page2")
tag := document.GetURL("/page2")
```

`GetURL` returns nil for a missing URL. `Tags` returns the tags in output order. Their fields remain editable. Blank URLs are ignored and the first tag for each original URL wins, including its metadata. `Add` accepts URL pointers, `AddURLs` accepts strings and `AddModels` accepts `Sitemapable` models.

Relative URLs are prefixed with the explicit base URL, including its path prefix. Absolute HTTP(S) URLs and protocol-relative URLs are preserved. The base URL must use HTTP(S) and cannot contain credentials, query parameters or a fragment.

Documents and generators are not safe for concurrent mutation. Each crawl starts with a fresh document.
