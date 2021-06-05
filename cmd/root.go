package cmd

import (
	"fmt"
	"github.com/opentracing/opentracing-go"
	config3 "github.com/uber/jaeger-client-go/config"
	jz "github.com/uber/jaeger-client-go/log/zap"
	"github.com/uber/jaeger-lib/metrics/prometheus"
	"math/rand"
	"os"
	"runtime"
	"store/config"
	"store/library/log"

	config2 "store/library/config"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"go.uber.org/zap"
)

var buildTime, gitHash string

var (
	verbose, isShowVersion bool
	configFile             string

	Logger *log.Logger
	Cfg    config.Config

	closer func() error
)

var RootCmd = &cobra.Command{
	Use:   "root",
	Short: "root",
	Long:  `root`,
	Run: func(cmd *cobra.Command, args []string) {
		if isShowVersion {
			color.HiYellow("Golang Env: %s %s/%s", runtime.Version(), runtime.GOOS, runtime.GOARCH)
			color.Cyan("UTC build time:%s", buildTime)
			color.Yellow("Build from repo version: %s", gitHash)
		}

	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the RootCmd.
func Execute(bTime, gHash string) {

	buildTime = bTime
	gitHash = gHash

	rand.Seed(time.Now().UnixNano())

	defer func() {
		if closer != nil {
			err := closer()
			if err != nil {
				fmt.Println(err)
			}
		}
	}()

	fmt.Println(RootCmd.Execute())
}

func init() {
	cobra.OnInitialize(initConfig, initLogger)
	RootCmd.Flags().BoolVarP(&isShowVersion, "version", "V", false, "show binary build information")
	RootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", true, "verbose")
	RootCmd.PersistentFlags().StringVar(&configFile, "config", "config.toml", "指定加载的配置文件")
}

func initConfig() {
	var err error
	err = config2.Parse(configFile, &Cfg)
	if err != nil {
		Logger.With(zap.Error(err)).Panic("failed to read config")
	}
}

func initLogger() {
	var err error
	if Logger, err = log.New(verbose); err != nil {
		fmt.Println("failed to init Logger:", err)
		os.Exit(1)
	}

	if Cfg.Yaeger.SamplingServerURL == "" || Cfg.Yaeger.LocalAgentHostPort == "" {
		return
	}

	// customize tracer
	mf := prometheus.New()

	tracer, clo, err := config3.Configuration{
		ServiceName: Cfg.App.Name,
		Sampler: &config3.SamplerConfig{
			Type:              "const",
			Param:             1,
			SamplingServerURL: Cfg.Yaeger.SamplingServerURL,
		},
		Reporter: &config3.ReporterConfig{
			LogSpans:           true,
			LocalAgentHostPort: Cfg.Yaeger.LocalAgentHostPort,
		},
	}.NewTracer(config3.Metrics(mf), config3.Logger(jz.NewLogger(Logger.Logger)))

	if err != nil {
		fmt.Println("failed to init tracer:", err)
		os.Exit(1)
	}
	opentracing.SetGlobalTracer(tracer)

	closer = func() error {
		if err = Logger.Sync(); err != nil {
			return err
		}
		if err = clo.Close(); err != nil {
			return err
		}
		return nil
	}
}
