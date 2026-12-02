---
title: Generating a sitemap
weight: 1
---

The easiest way is to crawl the given domain and generate a sitemap with all found links. The destination of the sitemap is specified by `path`:

```go
generator := sitemap.NewGenerator("https://example.com")
err := generator.WriteToFile(ctx, path)
```

In a Laravel application, use `sitemap.From(ctx).Generator(url)` to apply its configured base URL, public directory, crawler settings and clock. Standalone generators resolve relative output URLs against the seed's origin.

The generated sitemap will look similar to this:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1" xmlns:video="http://www.google.com/schemas/sitemap-video/1.1" xmlns:news="http://www.google.com/schemas/sitemap-news/0.9">
<url><loc>https://example.com/</loc></url>
<url><loc>https://example.com/page</loc></url>
</urlset>
```

Only successfully crawled pages are included. Modification times, priorities and frequencies are omitted unless you set them. Robots rules are respected by default. Individual failed pages are omitted, while terminal crawl errors and cancellation are returned to the caller. Use a crawler observer to inspect per-page failures.

## Manually adding links

You can manually add links to a crawled sitemap:

```go
document, err := sitemap.NewGenerator("https://example.com").GetSitemap(ctx)
if err != nil {
    return err
}
return document.AddURLs("/extra-page", "/another-extra-page").
    WriteToFile(ctx, sitemapPath)
```

`GetSitemap` returns all accepted URLs, including when splitting is enabled. This deliberately avoids the PHP generator's first-chunk-only return value. Reusing a generator starts a fresh crawl rather than accumulating old results. Ordering follows crawl completion and may vary with concurrency. Call `Sort` on the returned document if you need alphabetical output.
