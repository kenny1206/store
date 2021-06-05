package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"store/internal/order/web"
)

//run http api server
var order = &cobra.Command{
	Use:   "order",
	Short: "run order server",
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
	RootCmd.AddCommand(order)
}
