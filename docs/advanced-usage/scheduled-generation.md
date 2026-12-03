---
title: Scheduled generation
weight: 1
---

Your site will probably be updated from time to time. To let your sitemap reflect these changes, you can run the generator periodically. The easiest way is Laravel's default scheduling capabilities.

Define a function that generates the sitemap:

```go
func GenerateSitemap(ctx context.Context) error {
    cfg := config.From(ctx)
    return sitemap.From(ctx).Generator(cfg.App.URL).
        WriteToFile(ctx, cfg.App.PublicPath("sitemap.xml"))
}
```

Schedule it in `commands/schedule.go`, then pass the schedule to `laravel.Options.Schedule`:

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
    s.Call("sitemap:generate", GenerateSitemap).Daily()
}
```

Follow Laravel Go's scheduler deployment instructions to run `schedule:run` every minute.
