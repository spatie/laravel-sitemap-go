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

This returns an XML response with the correct `text/xml` content type. Invalid XML input returns Laravel's error response through `web.Fail`. Responses always render a single document, even if count-based splitting is enabled. Only file and disk writes split output.
