# Create and generate sitemaps with ease

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-sitemap-go?style=flat-square)](https://github.com/spatie/laravel-sitemap-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-sitemap-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-sitemap-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-sitemap-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-sitemap-go)

This package can generate a sitemap without you having to add URLs to it manually. This works by crawling your entire site.

```go
func generateSitemap(ctx context.Context) error {
    return sitemap.NewGenerator("https://example.com").WriteToFile(ctx, "public/sitemap.xml")
}
```

You can also create your sitemap manually:

```go
func writeSitemap(ctx context.Context) error {
    return sitemap.NewSitemap("https://example.com").
        AddURLs("/home", "/contact").
        Add(sitemap.NewURL("/blog").SetChangeFrequency(sitemap.Daily)).
        WriteToFile(ctx, "public/sitemap.xml")
}
```

Generate a sitemap and then add more links to it, attach images, videos, news and language alternates, or add your own models through the `Sitemapable` interface. Large sitemaps can be split by URL count or grouped by section with an optional sitemap index.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-sitemap-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-sitemap-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer:

```sh
go get github.com/spatie/laravel-sitemap-go@v0.1.1
```

Manual constructors and crawls work without booting Laravel. For application-scoped defaults and Laravel's test clock, install the package explicitly in `bootstrap/app.go`:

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

This package requires Laravel Go `go.laravel.com v0.1.0`.

## Usage

```go
func Sitemap(r *web.Request) *web.Response {
    return sitemap.From(r).Sitemap().AddURLs("/home", "/contact").Response()
}
```

The examples import `github.com/spatie/laravel-sitemap-go` as `sitemap`. `ctx` is a `context.Context`. In Laravel handlers, pass the request instead. Each service call creates a fresh document or generator. Configuration callbacks override environment defaults.

Crawler profiles, HTTP clients, JavaScript renderers, output renderers and storage adapters are replaceable. Models implement `ToSitemapTags() []*sitemap.URL`. The package defines no fixed model or job class. Laravel Go controls file visibility through the disk or bucket policy rather than PHP's per-file boolean.

XML text is escaped and invalid XML characters, unsafe option names and missing video locations return errors. Documents render before file writes begin, but filesystem failures can still leave partial output. Crawls honor context cancellation and robots rules by default. Only crawl sites you are authorized to access, as configured HTTP clients and browser renderers may reach private networks.

Crawler requests preserve query encoding and order unless you configure query defaults. When including subdomains through a custom crawl profile, `www` is included too.

See the [documentation](https://spatie.be/docs/laravel-sitemap-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-sitemap-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
