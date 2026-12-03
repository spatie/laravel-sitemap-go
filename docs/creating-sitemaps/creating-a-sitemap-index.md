---
title: Creating a sitemap index
weight: 3
---

You can create a sitemap index:

```go
func writeIndex(ctx context.Context, path string) error {
    return sitemap.NewIndex("https://example.com").
        AddURLs(ctx, "/pages_sitemap.xml", "/posts_sitemap.xml").WriteToFile(ctx, path)
}
```

You can pass an `Entry` to manually set its modification date:

```go
index.Add(sitemap.NewEntry("/archive.xml", modifiedAt))
index.Add(&sitemap.Entry{Loc: "/undated.xml"})
```

`AddURLs` uses the current time for the modification date. Indexes created with `sitemap.From(ctx).Index()` use Laravel's application clock.

You can check if the index contains a specific sitemap and retrieve it:

```go
exists := index.HasSitemap("/pages_sitemap.xml")
entry := index.GetSitemap("/pages_sitemap.xml")
```

`GetSitemap` returns nil when the sitemap is not in the index.

The generated sitemap index will look similar to this:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
<sitemap>
<loc>https://example.com/pages_sitemap.xml</loc>
<lastmod>2016-01-01T00:00:00Z</lastmod>
</sitemap>
</sitemapindex>
```
