---
title: Installation & setup
weight: 2
---

You can install the package with Go 1.27 or newer:

```sh
go get github.com/spatie/laravel-sitemap-go@v0.1.2
```

## Registering the package

The manual constructors and generator work without booting Laravel. To use application settings and the application clock, register the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-sitemap-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{sitemap.New()},
    }
}
```

This package uses Laravel Go `go.laravel.com v0.1.0` and the released `github.com/spatie/crawler-go` module. Installing the module alone does not register the Laravel package.

## Configuration

Go applications configure the package with typed callbacks instead of publishing PHP config files. Callbacks run after the environment defaults:

```go
sitemap.New(func(cfg *sitemap.Config) {
    cfg.BaseURL = "https://example.com"
    cfg.PublicDirectory = "public"
})
```

`SITEMAP_BASE_URL` defaults to the application's `APP_URL`. `SITEMAP_PUBLIC_DIRECTORY` defaults to its public directory. `sitemap.From(ctx).Sitemap()`, `.Index()` and `.Generator(url)` create fresh instances, never shared mutable documents.

Set `Config.ConfigureCrawler` to configure the underlying HTTP client, profile or JavaScript renderer for every application generator. Set `Config.Renderer` to replace XML rendering, the equivalent of overriding the PHP package's views. The default `XMLRenderer` remains available to embed or delegate to.

Laravel Go v0.1.0 does not override the first registered service by appending another service of the same type. Use these explicit configuration callbacks instead. Registration is repeatable across isolated test applications.
