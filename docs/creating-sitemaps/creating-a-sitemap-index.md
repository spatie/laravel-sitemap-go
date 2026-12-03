---
title: Creating a sitemap index
weight: 3
---

You can create a sitemap index:

```go
index := sitemap.NewIndex("https://example.com").
    AddURLs(ctx, "/pages_sitemap.xml", "/posts_sitemap.xml")
err := index.WriteToFile(ctx, sitemapIndexPath)
```

You can pass an `Entry` to manually set its modification date:

```go
index.Add(sitemap.NewEntry("/archive.xml", modifiedAt))
index.Add(&sitemap.Entry{Loc: "/undated.xml"})
```

`AddURLs` dates entries using the index's clock. Standalone indexes use system time. Indexes created with `sitemap.From(ctx).Index()` use Laravel's application clock, including frozen test time. An explicit nil `LastModificationDate` omits the date.

You can check if the index contains a specific sitemap and retrieve it:

```go
exists := index.HasSitemap("/pages_sitemap.xml")
entry := index.GetSitemap("/pages_sitemap.xml")
```

`GetSitemap` returns nil for a missing entry. Unlike URL sets, indexes preserve duplicate entries.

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
