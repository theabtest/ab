package scaffold

import (
	"errors"
	"fmt"
	"strings"
)

func RuntimeValidator(runtime string) error {
	switch Runtime(runtime) {
	case RuntimeDeno:
		return nil
	default:
		return fmt.Errorf("unsupported runtime: %s", runtime)
	}
}

func StringValidator(message string) func(string) error {
	return func(v string) error {
		if strings.TrimSpace(v) == "" {
			return errors.New(message)
		}
		return nil
	}
}
