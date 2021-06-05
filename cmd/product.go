package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"store/internal/product/web"
)

//run http api server
var product = &cobra.Command{
	Use:   "product",
	Short: "run product server",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {

		if !Cfg.DB.Verbose {
			Cfg.DB.Verbose = verbose
		}

		server, err := web.NewServer(Cfg.App, Cfg.DB, Logger)
		if err != nil {
			Logger.Panic("failed to create server", zap.Error(err))
		}
		if err = server.Run(); err != nil {
			Logger.Fatal("web server exit", zap.Error(err))
		}
	},
}

func init() {
	RootCmd.AddCommand(product)
}
