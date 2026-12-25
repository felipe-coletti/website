package config

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// LoadEnv reads KEY=VALUE variables from a .env file, without overwriting
// the ones already in the environment. It accepts blank lines, comments (#),
// the "export " prefix and values in single or double quotes.
func LoadEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}

		if err := os.Setenv(key, parseValue(strings.TrimSpace(value))); err != nil {
			return err
		}
	}

	return scanner.Err()
}

func parseValue(value string) string {
	if len(value) >= 2 {
		if quote := value[0]; (quote == '"' || quote == '\'') && value[len(value)-1] == quote {
			return value[1 : len(value)-1]
		}
	}

	// Comment at the end of an unquoted value: KEY=value # comment
	if i := strings.Index(value, " #"); i >= 0 {
		value = strings.TrimSpace(value[:i])
	}

	return value
}

// IsNotExist reports that the .env file doesn't exist (optional in production)
func IsNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}
