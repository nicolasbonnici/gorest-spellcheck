package spellcheck

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest/logger"
	"github.com/nicolasbonnici/gorest/plugin"
)

const (
	modulePath = "github.com/nicolasbonnici/gorest-spellcheck"
	checkPath  = "/api/spellcheck"
)

var (
	_ plugin.Plugin           = (*SpellcheckPlugin)(nil)
	_ plugin.Middleware       = (*SpellcheckPlugin)(nil)
	_ plugin.EndpointSetup    = (*SpellcheckPlugin)(nil)
	_ plugin.ManifestProvider = (*SpellcheckPlugin)(nil)
)

type SpellcheckPlugin struct {
	config     Config
	handler    *Handler
	middleware *Middleware
}

func NewPlugin() plugin.Plugin {
	return &SpellcheckPlugin{}
}

func (p *SpellcheckPlugin) Name() string {
	return "spellcheck"
}

func (p *SpellcheckPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
		// The check endpoint reads a body and writes nothing, so it is
		// public by design.
		WriteRoutes: []plugin.Route{{Method: fiber.MethodPost, Path: checkPath, Public: true}},
	}
}

func (p *SpellcheckPlugin) Initialize(raw map[string]any) error {
	cfg, _, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	p.config = *cfg

	spellchecker, err := NewSpellchecker(&p.config)
	if err != nil {
		logger.Log.Error("Failed to initialize spellchecker", "error", err)
		return err
	}

	p.handler = NewHandler(&p.config, spellchecker)

	middleware, err := NewMiddleware(&p.config, spellchecker)
	if err != nil {
		logger.Log.Error("Failed to initialize middleware", "error", err)
		return err
	}
	p.middleware = middleware

	logger.Log.Info("Spellcheck plugin initialized successfully",
		"enabled", p.config.Enabled,
		"default_language", p.config.DefaultLanguage,
		"max_text_length", p.config.MaxTextLength)
	return nil
}

func (p *SpellcheckPlugin) Handler() fiber.Handler {
	if p.config.Enabled && p.middleware != nil {
		return p.middleware.Validate()
	}

	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

func (p *SpellcheckPlugin) SetupEndpoints(router fiber.Router) error {
	if p.handler == nil {
		logger.Log.Warn("Spellcheck plugin handler not initialized, skipping endpoint registration")
		return nil
	}

	router.Post(checkPath, p.handler.Check)
	return nil
}

func (p *SpellcheckPlugin) Config() *Config {
	return &p.config
}
