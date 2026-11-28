package odoo

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnvMap holds key=value pairs loaded from env / .env / ~/.config/hodoo/env.
type EnvMap map[string]string

// ResolveConfig loads credentials in order:
// explicit flags -> process env -> .env (at or above cwd) -> ~/.config/hodoo/env.
// Returns Config and an optional warning (e.g. if ~/.config/hodoo/env is not 0600).
func ResolveConfig(urlFlag, keyFlag, dbFlag string) (Config, string) {
	dotEnv := loadNearestDotEnv()
	userEnv, warn := loadUserEnv()

	pick := func(flagVal, envKey string) string {
		if flagVal != "" {
			return flagVal
		}
		if v := os.Getenv(envKey); v != "" {
			return v
		}
		if v, ok := dotEnv[envKey]; ok && v != "" {
			return v
		}
		return userEnv[envKey]
	}

	return Config{
		BaseURL:    pick(urlFlag, "ODOO_URL"),
		APIKey:     pick(keyFlag, "ODOO_API_KEY"),
		DB:         pick(dbFlag, "ODOO_DB"),
		RetryReads: true,
	}, warn
}

// UserEnvPath returns ~/.config/hodoo/env.
func UserEnvPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hodoo", "env"), nil
}

// SetUserEnvKey sets or updates a key in ~/.config/hodoo/env with 0600 permissions.
func SetUserEnvKey(key, value string) error {
	p, err := UserEnvPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	var lines []string
	if raw, err := os.ReadFile(p); err == nil {
		lines = strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	}
	updated := false
	prefix := key + "="
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			lines[i] = fmt.Sprintf("%s=%s", key, value)
			updated = true
			break
		}
	}
	if !updated {
		if len(lines) == 1 && lines[0] == "" {
			lines = nil
		}
		lines = append(lines, fmt.Sprintf("%s=%s", key, value))
	}
	content := strings.Join(lines, "\n") + "\n"
	return os.WriteFile(p, []byte(content), 0o600)
}

func loadNearestDotEnv() EnvMap {
	cwd, err := os.Getwd()
	if err != nil {
		return nil
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, ".env")
		if m, err := parseEnvFile(p); err == nil {
			return m
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	return nil
}

func loadUserEnv() (EnvMap, string) {
	p, err := UserEnvPath()
	if err != nil {
		return nil, ""
	}
	info, err := os.Stat(p)
	if err != nil {
		return nil, ""
	}
	var warn string
	if info.Mode().Perm()&0o077 != 0 {
		warn = fmt.Sprintf("warning: %s has permissions %o; run `chmod 600 %s`", p, info.Mode().Perm(), p)
	}
	m, err := parseEnvFile(p)
	if err != nil {
		return nil, warn
	}
	return m, warn
}

func parseEnvFile(path string) (EnvMap, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := make(EnvMap)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		out[k] = v
	}
	return out, sc.Err()
}
