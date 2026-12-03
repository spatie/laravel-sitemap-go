---
title: Grouping URLs into multiple sitemaps
weight: 5
---

Splitting large sitemaps divides URLs across files purely by count. Sometimes you instead want to group URLs by meaning, for example one sitemap for your blog and another for the rest of the site. Grouping like this makes it easier to track indexing coverage per section in Google Search Console.

Pass a function to `WriteGroupedToFile`. It receives each `URL` and returns the path of the file that URL belongs in. Every distinct path becomes its own sitemap file:

```go
err := sitemap.NewGenerator("https://example.com").
    WriteGroupedToFile(ctx, func(tag *sitemap.URL) string {
        if strings.HasPrefix(tag.Path(), "/blog") {
            return "public/sitemap-blog.xml"
        }
        return "public/sitemap-pages.xml"
    })
```

Returning an empty string leaves that URL out of every sitemap, so the function doubles as a filter.

## Writing a sitemap index

By default no sitemap index is written. Call `SitemapIndexPath` to generate an index that references each written sitemap:

```go
generator := sitemap.NewGenerator("https://example.com").
    PublicDirectory("public").
    SitemapIndexPath("public/sitemap.xml")
err := generator.WriteGroupedToFile(ctx, determinePath)
```

Files inside the public directory retain their path below that directory in the index. Files outside it are referenced by basename. Group output paths must come from your application, not untrusted URL text.

## Combining with a maximum number of tags

When you combine grouping with `MaxTagsPerSitemap`, a group that exceeds the limit is split further into numbered files. Each chunk is listed in the index. Groups within the limit retain their original filename:

```go
err := generator.MaxTagsPerSitemap(20000).
    WriteGroupedToFile(ctx, determinePath)
```

Output collisions between groups, numbered chunks and the optional index return an error before any files are written. Filesystem errors can still leave partial output.
