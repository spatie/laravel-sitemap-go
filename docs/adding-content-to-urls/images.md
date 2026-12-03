---
title: Images
weight: 2
---

URLs can have images. See the [Google Image Sitemaps documentation](https://developers.google.com/search/docs/crawling-indexing/sitemaps/image-sitemaps) for more information.

```go
document := sitemap.NewSitemap("https://example.com").Add(
    sitemap.NewURL("/").AddImage(sitemap.Image{
        URL: "/images/home.jpg",
        Caption: "Home page image",
        Title: "Home",
        GeoLocation: "Antwerp, Belgium",
        License: "https://example.com/license",
    }),
)
err := document.WriteToFile(ctx, sitemapPath)
```

Empty optional fields are omitted. The image URL is resolved using the document's base URL. Caption, title, location and license preserve the PHP API, even where Google's current guidance no longer uses every field.
