package signal

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func InterruptHandler() error {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	terminateError := fmt.Errorf("%s", <-c)

	// Place whatever shutdown handling you want here

	return terminateError
}
