---
title: Introduction
weight: 1
---

This package can generate a sitemap without you having to add URLs to it manually. This works by crawling your entire site.

```go
func generateSitemap(ctx context.Context, path string) error {
    return sitemap.NewGenerator("https://example.com").WriteToFile(ctx, path)
}
```

You can also create your sitemap manually:

```go
func manualSitemap(ctx context.Context, path string) error {
    return sitemap.NewSitemap("https://example.com").Add(
        sitemap.NewURL("/home").SetLastModificationDate(time.Now().AddDate(0, 0, -1)),
    ).WriteToFile(ctx, path)
}
```

Or you can have the best of both worlds by generating a sitemap and then adding more links to it:

```go
func sitemapWithExtraLinks(ctx context.Context, path string) error {
    document, err := sitemap.NewGenerator("https://example.com").GetSitemap(ctx)
    if err != nil {
        return err
    }
    return document.AddURLs("/extra-page").WriteToFile(ctx, path)
}
```

You can also add your models directly by implementing the `Sitemapable` interface. Models return a slice of URL tags so one model can emit several translations or return nil to exclude itself.

Import `context` and `github.com/spatie/laravel-sitemap-go` as `sitemap`, plus `time` for dates. The examples belong inside a function returning `error`. In Laravel handlers, pass `r` as the context. Use `date.Now(ctx)` instead of `time.Now()` inside a Laravel application so its test clock applies.
