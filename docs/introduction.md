---
title: Introduction
weight: 1
---

This package can generate a sitemap without you having to add URLs to it manually. This works by crawling your entire site.

```go
generator := sitemap.NewGenerator("https://example.com")
err := generator.WriteToFile(ctx, path)
```

You can also create your sitemap manually:

```go
document := sitemap.NewSitemap("https://example.com").Add(
    sitemap.NewURL("/home").SetLastModificationDate(time.Now().AddDate(0, 0, -1)),
)
err := document.WriteToFile(ctx, path)
```

Or you can have the best of both worlds by generating a sitemap and then adding more links to it:

```go
document, err := sitemap.NewGenerator("https://example.com").GetSitemap(ctx)
if err != nil {
    return err
}
return document.AddURLs("/extra-page").WriteToFile(ctx, path)
```

You can also add your models directly by implementing the `Sitemapable` interface. Models return a slice of URL tags so one model can emit several translations or return nil to exclude itself.

The examples use `sitemap` for `github.com/spatie/laravel-sitemap-go` and `ctx` for a `context.Context`. In Laravel handlers, pass `r`. Use `date.Now(ctx)` instead of `time.Now()` inside a Laravel application so its test clock applies.
