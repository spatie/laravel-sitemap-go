---
title: Writing to disks
weight: 2
---

You can use one of your available filesystem disks to write the sitemap to:

```go
document := sitemap.From(ctx).Sitemap().AddURLs("/home")
err := document.WriteToDisk(ctx, storage.Use("public"), "sitemap.xml")
```

A sitemap index can also be written to a disk:

```go
index := sitemap.From(ctx).Index().
    AddURLs(ctx, "/pages_sitemap.xml", "/posts_sitemap.xml")
err := index.WriteToDisk(ctx, storage.Use("public"), "sitemap.xml")
```

Laravel Go controls visibility through the disk or bucket policy, not a per-file boolean. Choose a public disk or public bucket for a sitemap that must be accessible to search engines.
