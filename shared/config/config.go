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

// USER_SERVICE_DB_; // TAG_SERVICE_DB_; ...
func PostgresDSN(prefix string) string {
	host := String(prefix+"HOST", "localhost")
	port := String(prefix+"PORT", "5432")
	name := String(prefix+"NAME", "lifebook_users")
	user := String(prefix+"USER", "lifebook")
	pass := String(prefix+"PASSWORD", "change_me_in_local_env")
	sslmode := String(prefix+"SSLMODE", "disable")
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
