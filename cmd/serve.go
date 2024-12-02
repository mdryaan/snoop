package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/mdryaan/snoop/internal/logger"
	"github.com/mdryaan/snoop/internal/output"
	"github.com/mdryaan/snoop/internal/server"
	"github.com/mdryaan/snoop/internal/storage"
	"github.com/mdryaan/snoop/internal/utils"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP listener and log incoming requests",
	RunE:  runServe,
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.Flags().String("host", "127.0.0.1", "Host address to bind to")
	serveCmd.Flags().Int("port", 9000, "Port to listen on")
	serveCmd.Flags().String("output", "pretty", "Output format: pretty or json")
	serveCmd.Flags().String("save", "", "Save requests to this NDJSON file")
	serveCmd.Flags().Int64("max-body", 2048, "Maximum body bytes to display")
	serveCmd.Flags().StringSlice("ignore-paths", nil, "Comma-separated paths to skip logging")
	serveCmd.Flags().Int("response-code", 200, "Status code to respond with")
	serveCmd.Flags().String("response-body", "", "Body to respond with")
	serveCmd.Flags().Bool("cors", false, "Add CORS headers to all responses")
}

func runServe(cmd *cobra.Command, _ []string) error {
	noColor, _ := cmd.Flags().GetBool("no-color")
	if noColor {
		color.NoColor = true
	}

	host, _ := cmd.Flags().GetString("host")
	port, _ := cmd.Flags().GetInt("port")
	outputFmt, _ := cmd.Flags().GetString("output")
	saveFile, _ := cmd.Flags().GetString("save")
	maxBody, _ := cmd.Flags().GetInt64("max-body")
	ignorePaths, _ := cmd.Flags().GetStringSlice("ignore-paths")
	responseCode, _ := cmd.Flags().GetInt("response-code")
	responseBody, _ := cmd.Flags().GetString("response-body")
	corsEnabled, _ := cmd.Flags().GetBool("cors")

	formatter := output.New(output.Format(outputFmt), noColor || !utils.IsTTY(os.Stdout))
	var loggers []logger.Logger
	loggers = append(loggers, logger.NewConsoleLogger(os.Stdout, formatter))

	var fileLogger *logger.FileLogger
	if saveFile != "" {
		fl, err := logger.NewFileLogger(saveFile)
		if err != nil {
			return fmt.Errorf("opening save file: %w", err)
		}
		fileLogger = fl
		loggers = append(loggers, fl)
	}
	defer func() {
		if fileLogger != nil {
			fileLogger.Close()
		}
	}()

	store := storage.NewMemoryStore(100)
	ml := logger.NewMultiLogger(loggers...)

	// Normalize ignore-paths: trim spaces.
	for i, p := range ignorePaths {
		ignorePaths[i] = strings.TrimSpace(p)
	}

	handlerCfg := server.HandlerConfig{
		MaxBody:      maxBody,
		IgnorePaths:  ignorePaths,
		ResponseCode: responseCode,
		ResponseBody: responseBody,
		Logger:       ml,
		Store:        store,
	}

	h := server.NewHandler(handlerCfg)
	if corsEnabled {
		h = server.WithCORS(h)
	}

	srvCfg := server.Config{Host: host, Port: port}
	srv := server.New(srvCfg, h)

	fmt.Fprintf(os.Stderr, "snoop listening on http://%s:%d\n", host, port)

	return srv.ListenAndServe()
}
