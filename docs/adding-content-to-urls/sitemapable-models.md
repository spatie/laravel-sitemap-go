---
title: Sitemapable models
weight: 5
---

You can add your models directly by implementing the `Sitemapable` interface:

```go
type Post struct {
    Slug string
    UpdatedAt time.Time
}

func (post Post) ToSitemapTags() []*sitemap.URL {
    return []*sitemap.URL{
        sitemap.NewURL("/blog/" + post.Slug).
            SetLastModificationDate(post.UpdatedAt),
    }
}
```

Now you can add a single post model to the sitemap or a whole collection:

```go
document := sitemap.NewSitemap("https://example.com").AddModels(post)
for _, post := range posts {
    document.AddModels(post)
}
```

This way you can add all your pages without crawling them. Models are ordinary Go types, including Laravel models. There is no fixed package model or class-name setting to replace. Return multiple tags for translations or nil to exclude the model. Fetch records using your application's own queries and pass them here.
