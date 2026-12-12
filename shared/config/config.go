package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func String(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return fallback
}

func Duration(key string, fallback time.Duration) time.Duration {
	v := String(key, "")
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

// USER_SERVICE; TAG_SERVICE; ...
func PostgresDSN(prefix string) string {
	if v := os.Getenv(prefix + "_DB_DATABASE_URL"); v != "" {
		return v
	}
	host := String(prefix+"_DB_HOST", "localhost")
	port := String(prefix+"_DB_PORT", "5432")
	name := String(prefix+"_DB_NAME", "lifebook_users")
	user := String(prefix+"_DB_USER", "lifebook")
	pass := String(prefix+"_DB_PASSWORD", "change_me_in_local_env")
	sslmode := String(prefix+"_DB_SSLMODE", "disable")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, name, sslmode)
}

// func MustString(key string) (string, error) {
// 	v := String(key, "")
// 	if v == "" {
// 		return "", fmt.Errorf("missing required env var %s", key)
// 	}
// 	return v, nil
// }

// func Int(key string, fallback int) (int, error) {
// 	v := String(key, "")
// 	if v == "" {
// 		return fallback, nil
// 	}
// 	n, err := strconv.Atoi(v)
// 	if err != nil {
// 		return 0, fmt.Errorf("invalid int env var %s: %w", key, err)
// 	}
// 	return n, nil
// }

// func Bool(key string, fallback bool) (bool, error) {
// 	v := String(key, "")
// 	if v == "" {
// 		return fallback, nil
// 	}
// 	b, err := strconv.ParseBool(v)
// 	if err != nil {
// 		return false, fmt.Errorf("invalid bool env var %s: %w", key, err)
// 	}
// 	return b, nil
// }
