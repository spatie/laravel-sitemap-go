---
title: Sorting URLs
weight: 8
---

You can sort the URLs in your sitemap alphabetically using the `Sort` method. This is useful for maintaining a consistent order in your sitemap files.

```go
document := sitemap.NewSitemap("https://example.com").
    AddURLs("/zoo", "/blog", "/about", "/contact").Sort()
```

## Case sensitivity

The sort operation is case-sensitive, with uppercase letters sorted before lowercase letters. For example:

```go
document := sitemap.NewSitemap("https://example.com").
    AddURLs("/Zebra", "/apple", "/BANANA").Sort()
// Results in order: /BANANA, /Zebra, /apple
```

## Method chaining

`Sort` returns the sitemap instance, allowing you to chain it with other methods:

```go
err := document.Sort().WriteToFile(ctx, sitemapPath)
```
