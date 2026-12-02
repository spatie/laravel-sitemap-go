---
title: Adding an XSL stylesheet
weight: 6
---

You can add an XSL stylesheet processing instruction to make your sitemaps human readable in browsers. Call `SetStylesheet` on either a `Sitemap` or `Index`:

```go
document := sitemap.NewSitemap("https://example.com").
    SetStylesheet("/sitemap.xsl").AddURLs("/page1")
err := document.WriteToFile(ctx, sitemapPath)
```

```go
index := sitemap.NewIndex("https://example.com").
    SetStylesheet("/sitemap-index.xsl").AddURLs(ctx, "/pages_sitemap.xml")
err := index.WriteToFile(ctx, sitemapIndexPath)
```

When using `MaxTagsPerSitemap` on a sitemap with a stylesheet set, the stylesheet is propagated to both the generated index and all chunk sitemaps.
