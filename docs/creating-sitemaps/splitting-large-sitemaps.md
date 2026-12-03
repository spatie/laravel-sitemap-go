---
title: Splitting large sitemaps
weight: 4
---

When you have a large number of URLs, you can automatically split them into multiple sitemap files with a sitemap index. Call `MaxTagsPerSitemap` to set the maximum number of URLs per file.

## When using the sitemap generator

```go
err := sitemap.NewGenerator("https://example.com").
    MaxTagsPerSitemap(20000).
    WriteToFile(ctx, "public/sitemap.xml")
```

## When building a sitemap manually

This also works when building a sitemap manually. When the number of unique URLs exceeds the limit, `WriteToFile` and `WriteToDisk` create chunk files such as `sitemap_0.xml` and `sitemap_1.xml`, and write a sitemap index as the main file:

```go
document := sitemap.NewSitemap("https://example.com").
    MaxTagsPerSitemap(20000)
document.AddURLs("/page1", "/page2")
err := document.WriteToFile(ctx, "public/sitemap.xml")
```

If the number of URLs is within the limit, a single sitemap file is written as normal.
