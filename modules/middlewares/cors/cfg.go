package corsModule

import "github.com/spf13/viper"

func init() {
	DefaultConfig()
}

func DefaultConfig() {
	// Initialize CORS settings
	viper.SetDefault("cors.allow_origin", []string{"http://localhost:3000"})
	viper.SetDefault("cors.allow_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allow_headers", []string{"Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"})
	viper.SetDefault("cors.expose_headers", []string{"Content-Length", "Content-Range"})
	viper.SetDefault("cors.max_age", 86400)
	viper.SetDefault("cors.allow_credentials", true)
}
