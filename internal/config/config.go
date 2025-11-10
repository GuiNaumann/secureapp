package config

import (
	"os"

	toml "github.com/pelletier/go-toml/v2"
)

type DatabaseConfig struct {
	DATABASE_URL string
}
type SecurityConfig struct {
	COOKIE_ENCRYPTION_KEY string
	JWT_SECRET            string
}
type PathConfig struct {
	FileServerRootPath  string
	LogoPath            string
	FavIconPath         string
	EmailImagesRootPath string
	RedirectUrl         string
	HTMLRootPath        string
	LogsRootPath        string
}
type TLSConfig struct {
	IsTLS bool
	Cert  string
	Key   string
}
type ServerDomainConfig struct {
	ServerDomain   string
	UseCloudSql    string
	EnableRedirect bool
}
type Config struct {
	Domain             string
	Database           DatabaseConfig
	Security           SecurityConfig
	Path               PathConfig
	TLS                TLSConfig
	ServerDomainConfig ServerDomainConfig
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	err = toml.Unmarshal(b, &c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
