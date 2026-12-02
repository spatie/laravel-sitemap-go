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

Laravel Go controls visibility through the disk or bucket policy, not a per-file boolean. Choose a public disk or public bucket for a sitemap that must be accessible to search engines. Writing a public URL never changes the bucket's permissions.

`WriteToDisk` accepts any `Disk` implementing `Put(context.Context, string, []byte) error`. You can replace storage with an adapter without changing the sitemap renderer. Split disk indexes retain the supplied directory path, so `maps/site.xml` references `maps/site_0.xml`. Plain filesystem writes reference the chunk's basename instead.

All output renders before writes begin. XML validation failures cannot leave a partially rendered sitemap set, but storage failures can leave some files written. Writes are not transactional. Parent directories must exist for plain filesystem writes. Laravel's disks manage their own directory creation.
