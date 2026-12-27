---
title: Installation & setup
weight: 2
---

## Upgrading to v0.1.5

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

You can install the package with Go 1.27 or newer:

```sh
go get github.com/spatie/laravel-sitemap-go@v0.1.5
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

This package requires Laravel Go `go.laravel.com v0.7.0`.

## Configuration

Go applications configure the package with typed callbacks instead of publishing PHP config files. Callbacks run after the environment defaults:

```go
sitemap.New(func(cfg *sitemap.Config) {
    cfg.BaseURL = "https://example.com"
    cfg.PublicDirectory = "public"
})
```

`SITEMAP_BASE_URL` defaults to the application's `APP_URL`. `SITEMAP_PUBLIC_DIRECTORY` defaults to its public directory.

Set `Config.ConfigureCrawler` to configure the underlying HTTP client, profile or JavaScript renderer for every application generator. Set `Config.Renderer` to replace XML rendering, the equivalent of overriding the PHP package's views. The default `XMLRenderer` remains available to embed or delegate to.
