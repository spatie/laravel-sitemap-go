---
title: Videos
weight: 3
---

URLs can have video metadata. See the [Google Video Sitemaps documentation](https://developers.google.com/search/docs/crawling-indexing/sitemaps/video-sitemaps) for more information.

You can set the required attributes like so:

```go
document := sitemap.NewSitemap("https://example.com").Add(
    sitemap.NewURL("/").AddVideo(sitemap.Video{
        ThumbnailLoc: "https://example.com/images/thumbnail.jpg",
        Title: "Video title",
        Description: "Video description",
        ContentLoc: "https://example.com/videos/source.mp4",
        PlayerLoc: "https://example.com/video/123",
    }),
)
err := document.WriteToFile(ctx, sitemapPath)
```

Provide at least one of `ContentLoc` and `PlayerLoc`. Use absolute URLs for video locations.

If you want to pass optional parameters like `family_friendly`, `live`, `platform`, or tags:

```go
video := sitemap.Video{
    ThumbnailLoc: "https://example.com/thumbnail.jpg",
    Title: "Video title",
    Description: "Video description",
    ContentLoc: "https://example.com/source.mp4",
    Options: map[string]string{"family_friendly": sitemap.Yes, "live": sitemap.No},
    Allow: map[string]string{"platform": sitemap.Mobile},
    Deny: map[string]string{"restriction": "CA"},
    Tags: []string{"cooking", "recipes"},
}
document.Add(sitemap.NewURL("/recipe").AddVideo(video))
```
