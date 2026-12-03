---
title: Returning a response
weight: 7
---

Both `Sitemap` and `Index` have a `Response` method, so you can return them from a Laravel handler:

```go
func Sitemap(r *web.Request) *web.Response {
    return sitemap.From(r).Sitemap().AddURLs("/page1", "/page2").Response()
}

func SitemapIndex(r *web.Request) *web.Response {
    return sitemap.From(r).Index().
        AddURLs(r, "/pages_sitemap.xml", "/posts_sitemap.xml").Response()
}
```

This returns an XML response with the correct `text/xml` content type. To split large sitemaps, write them to files or a disk instead.
