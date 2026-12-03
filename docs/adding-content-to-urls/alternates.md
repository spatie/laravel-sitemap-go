---
title: Alternates
weight: 1
---

Multilingual sites may have several alternate versions of the same page, one per language. You can add alternates using `AddAlternate`, which takes an alternate URL and the locale it belongs to.

```go
document := sitemap.NewSitemap("https://example.com").Add(
    sitemap.NewURL("/extra-page").
        AddAlternate("/extra-pagina", "nl").
        AddAlternate("/page-supplementaire", "fr"),
)
err := document.WriteToFile(ctx, sitemapPath)
```

Alternate URLs are resolved using the document's base URL. Use the locale `x-default` for a fallback page.
