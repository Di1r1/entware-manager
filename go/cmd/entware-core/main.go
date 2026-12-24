// Copyright (c) 2026 Di1r1 — https://github.com/Di1r1/entware-manager
// entware-core — multi-call бинарник для entware-pkg, entware-services,
// entware-smart и entware-logger. На роутере вызывается через относительные
// symlink'и entware-* -> entware-core (argv[0] сохраняет имя приложения).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"entware-manager/internal/apps"
	_ "entware-manager/internal/buildinfo"
	_ "entware-manager/internal/localtime"
)

// resolveApp определяет приложение по basename(argv[0]) либо по первому
// аргументу для самого entware-core ("entware-core pkg|services|smart|logger",
// допускаются и полные имена entware-pkg и т.п.).
func resolveApp(argv0 string, args []string) (string, error) {
	base := filepath.Base(argv0)
	switch base {
	case "entware-pkg":
		return "pkg", nil
	case "entware-services":
		return "services", nil
	case "entware-smart":
		return "smart", nil
	case "entware-logger":
		return "logger", nil
	case "entware-core":
		if len(args) == 0 {
			return "", fmt.Errorf("missing app name (expected pkg|services|smart|logger)")
		}
		name := strings.TrimPrefix(args[0], "entware-")
		switch name {
		case "pkg", "services", "smart", "logger":
			return name, nil
		default:
			return "", fmt.Errorf("unknown app %q (expected pkg|services|smart|logger)", args[0])
		}
	default:
		return "", fmt.Errorf("unknown app %q (argv[0] must be entware-pkg|entware-services|entware-smart|entware-logger or entware-core <app>)", base)
	}
}

func main() {
	app, err := resolveApp(os.Args[0], os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "entware-core: %v\n", err)
		os.Exit(2)
	}

	switch app {
	case "pkg":
		apps.RunPkg()
	case "services":
		apps.RunServices()
	case "smart":
		apps.RunSmart()
	case "logger":
		apps.RunLogger()
	}
}
