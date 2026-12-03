package sitemap

import (
	"context"
	"time"

	"github.com/spatie/crawler-go"
	laravel "go.laravel.com"
	"go.laravel.com/date"
)

// Config contains application-scoped defaults. Explicit callbacks override environment values.
type Config struct {
	BaseURL          string
	PublicDirectory  string
	Renderer         Renderer
	Clock            func(context.Context) time.Time
	ConfigureCrawler func(*crawler.Config)
}

type Package struct{ configure []func(*Config) }

// Service creates fresh documents using the application's configuration.
type Service struct{ config Config }

// New registers Sitemap with Laravel Go. Manual constructors do not require registration.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{
		BaseURL:         app.Env().String("SITEMAP_BASE_URL", app.Config().App.URL),
		PublicDirectory: app.Env().String("SITEMAP_PUBLIC_DIRECTORY", app.Config().App.PublicPath()),
		Renderer:        XMLRenderer{},
		Clock:           date.Now,
	}
	for _, configure := range p.configure {
		configure(&cfg)
	}
	if err := validateBase(cfg.BaseURL); err != nil {
		return err
	}
	app.Services(&Service{config: cfg})
	return nil
}

func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

func (service *Service) Sitemap() *Sitemap {
	s := NewSitemap(service.config.BaseURL)
	s.Renderer = service.config.Renderer
	s.Clock = service.config.Clock
	return s
}
func (service *Service) Index() *Index {
	i := NewIndex(service.config.BaseURL)
	i.Renderer = service.config.Renderer
	i.Clock = service.config.Clock
	return i
}

func (service *Service) Generator(url string) *Generator {
	g := NewGenerator(url)
	g.config = service.config
	return g
}

var _ laravel.Package = (*Package)(nil)
