package config

import (
	"flag"
	"os"
	"strings"
)

type Config struct {
	Address  string
	DataPath string
	ReadOnly bool
}

func Load(args []string) Config {
	defaults := Config{Address: envOr("ARCHIVEWEAVE_ADDR", ":8080"), DataPath: envOr("ARCHIVEWEAVE_DATA", "./archiveweave.json")}
	fs := flag.NewFlagSet("archiveweave", flag.ContinueOnError)
	address := fs.String("addr", defaults.Address, "HTTP listen address")
	data := fs.String("data", defaults.DataPath, "JSON data path")
	readOnly := fs.Bool("read-only", false, "serve without writes")
	_ = fs.Parse(args)
	return Config{Address: strings.TrimSpace(*address), DataPath: strings.TrimSpace(*data), ReadOnly: *readOnly}
}
func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
