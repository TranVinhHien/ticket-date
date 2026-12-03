package main

import (
	"context"
	"flag"
	"os"
	"strings"

	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	gateway "github.com/TranVinhHien/ticket-date/be/gateway"
	"github.com/TranVinhHien/ticket-date/be/gateway/config"
	"github.com/TranVinhHien/ticket-date/be/gateway/permissions"
)

var (
	confPath = flag.String("config", "", "Path to gateway config yaml file")
	permPath = flag.String("permissions", "", "Path to permissions.json file")
)

func findDefaultFile(candidates []string) string {
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return candidates[0]
}

func main() {
	flag.Parse()

	targetConfig := config.ResolveConfigFile(*confPath)

	cfg, err := config.LoadConfig(targetConfig)
	if err != nil {
		commonlogger.New(commonlogger.Config{Service: "gateway", Level: "ERROR"}).
			Fatal(context.Background(), "CONFIG_LOAD_ERROR", err, "Failed to load gateway configuration", commonlogger.Fields{"config_path": targetConfig})
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = os.Getenv("ENV")
	}
	if env == "" {
		env = "development"
	}

	stdLog := commonlogger.New(commonlogger.Config{
		Service:     cfg.App.Name,
		Environment: env,
		Version:     cfg.App.Version,
		Level:       cfg.Logger.Level,
		Pretty:      cfg.Logger.Pretty,
		Async:       true,
	})
	defer func() { _ = stdLog.Close() }()
	zlogger := *stdLog.Zerolog()

	stdLog.Info(context.Background(), "Gateway configuration loaded successfully", commonlogger.Fields{
		"config":       targetConfig,
		"port":         cfg.HttpServer.Port,
		"routes_count": len(cfg.Gateway.Routes),
	})

	// Load permissions evaluator:
	// Priority 1: Inline JSON from K8s Secret / ConfigMap / ENV (PERMISSIONS_CONTENT / PERMISSIONS_JSON)
	// Priority 2: Command line flag --permissions
	// Priority 3: Config file_path / PERMISSIONS_FILE / PERMISSIONS_FILE_PATH
	// Priority 4: Candidate search paths
	var evaluator *permissions.Evaluator
	if strings.TrimSpace(cfg.Permissions.Content) != "" {
		evaluator, err = permissions.NewEvaluatorFromString(cfg.Permissions.Content)
		if err != nil {
			zlogger.Warn().Err(err).Msg("Warning: failed to parse inline permissions content, falling back to file")
		} else {
			zlogger.Info().Msg("Loaded role permissions successfully from inline JSON (K8s Secret/ENV)")
		}
	}

	if evaluator == nil {
		targetPermFile := *permPath
		if targetPermFile == "" {
			targetPermFile = cfg.Permissions.FilePath
		}
		if _, err := os.Stat(targetPermFile); err != nil {
			targetPermFile = findDefaultFile([]string{
				"./config/permissions.json",
				"./permissions.json",
				"/etc/gateway/permissions.json",
				"./gateway/config/permissions.json",
				"../config/permissions.json",
			})
		}

		evaluator, err = permissions.NewEvaluator(targetPermFile)
		if err != nil {
			zlogger.Warn().Err(err).Str("file", targetPermFile).Msg("Warning: failed to load permissions file, using empty evaluator")
			evaluator, _ = permissions.NewEvaluator("")
		} else {
			zlogger.Info().Str("permissions_file", targetPermFile).Msg("Loaded role permissions successfully from file")
		}
	}

	server := gateway.NewServer(cfg, &zlogger, evaluator)
	if err := server.Run(); err != nil {
		stdLog.Fatal(context.Background(), "SERVER_START_ERROR", err, "Failed to start gateway server")
	}
}
