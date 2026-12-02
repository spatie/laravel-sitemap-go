---
title: News
weight: 4
---

You can add Google News tags to URLs. See the [Google News Sitemaps documentation](https://developers.google.com/search/docs/crawling-indexing/sitemaps/news-sitemap) for more information.

```go
document := sitemap.NewSitemap("https://example.com").Add(
    sitemap.NewURL("/news-article").AddNews(sitemap.News{
        Name: "Publication Name",
        Language: "en",
        Title: "Article title",
        PublicationDate: publishedAt,
    }),
)
err := document.WriteToFile(ctx, sitemapPath)
```

You can also pass optional parameters like `access` and `genres`:

```go
news := sitemap.News{
    Name: "Publication Name",
    Language: "en",
    Title: "Article title",
    PublicationDate: publishedAt,
    Options: map[string]string{
        "access": sitemap.Subscription,
        "genres": sitemap.Blog + ", " + sitemap.Opinion,
    },
}
document.Add(sitemap.NewURL("/news-article").AddNews(news))
```

Times retain their UTC offset and render as RFC 3339 with second precision. Option names are validated and option values are escaped text. These options preserve the PHP API, even where current search-engine guidance has changed.
