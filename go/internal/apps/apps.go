// Copyright (c) 2026 Di1r1 — https://github.com/Di1r1/entware-manager
// Package apps содержит ENDPOINT-диспетчеры для небольших Go-приложений,
// объединённых в multi-call бинарник entware-core (pkg/services/smart/logger).
package apps

import (
	"os"

	"entware-manager/internal/auth"
	"entware-manager/internal/cgiutil"
	"entware-manager/internal/logger"
	"entware-manager/internal/packages"
	"entware-manager/internal/services"
	"entware-manager/internal/smart"
)

// RunPkg — диспетчер entware-pkg (пакеты Entware).
func RunPkg() {
	ep := os.Getenv("ENDPOINT")
	if ep == "" {
		cgiutil.WriteError("ENDPOINT not set")
		return
	}

	if os.Getenv("REQUEST_METHOD") == "POST" && auth.IsCrossSiteOrigin() {
		cgiutil.WriteError(auth.CrossSiteDeny)
		return
	}

	switch ep {
	case "available":
		packages.Available()
	case "packages":
		packages.Installed()
	case "installed":
		packages.InstalledJSON()
	case "install":
		packages.Install()
	case "remove":
		packages.Remove()
	case "upgrade":
		packages.Upgrade()
	case "update":
		packages.Update()
	case "upgradable":
		packages.Upgradable()
	case "api":
		packages.HandleAPI()
	case "packages_log":
		packages.HandlePackagesLog()
	default:
		cgiutil.WriteError("unknown endpoint: " + ep)
	}
}

// RunServices — диспетчер entware-services (службы, watchdog, проверки).
func RunServices() {
	ep := os.Getenv("ENDPOINT")
	if ep == "" {
		cgiutil.WriteError("ENDPOINT not set")
		return
	}

	switch ep {
	case "services":
		services.HandleServices()
	case "service_action":
		services.HandleServiceAction()
	case "ttyd_control":
		services.HandleTTYDControl()
	case "service_watchdog_status":
		services.HandleWatchdogStatus()
	case "service_watchdog_action":
		services.HandleWatchdogAction()
	case "service_watchdog_config":
		services.HandleWatchdogConfig()
	case "service_watchdog_events":
		services.HandleWatchdogEvents()
	case "check_syntax":
		services.HandleCheckSyntax()
	case "check_deps":
		services.HandleCheckDeps()
	default:
		cgiutil.WriteError("unknown endpoint: " + ep)
	}
}

// RunSmart — диспетчер entware-smart (SMART дисков).
// Пустой ENDPOINT — обычный список дисков (спецслучай smart.cgi без ENDPOINT).
func RunSmart() {
	switch os.Getenv("ENDPOINT") {
	case "smart_config":
		smart.HandleSmartConfig()
	default:
		smart.HandleSmart()
	}
}

// RunLogger — диспетчер entware-logger (логи).
func RunLogger() {
	ep := os.Getenv("ENDPOINT")
	if ep == "" {
		cgiutil.WriteError("ENDPOINT not set")
		return
	}

	switch ep {
	case "logger_config":
		logger.HandleConfig()
	case "logger_view":
		logger.HandleView()
	case "logger_system_logs":
		logger.HandleSystemLogs()
	case "logger_system_log":
		logger.HandleSystemLog()
	case "logger_find_by_name":
		logger.HandleFind()
	case "logger_rotate":
		logger.HandleRotate()
	case "logger_clear":
		logger.HandleClear()
	case "logger_debug":
		logger.HandleLoggerDebug()
	case "logger_debug_path":
		logger.HandleLoggerDebugPath()
	default:
		cgiutil.WriteError("unknown endpoint: " + ep)
	}
}
