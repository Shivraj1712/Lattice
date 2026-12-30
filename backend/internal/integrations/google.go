package integrations

import (
	"github.com/Shivraj1712/Lattice.git/internal/config"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

func IntegrateGoogle(cfg *config.GoogleConfig) {
	goth.UseProviders(
		google.New(
			cfg.GoogleClient,
			cfg.GoogleSecret,
			cfg.GoogleCallbackURL,
			"email",
			"profile",
		),
	)
}
