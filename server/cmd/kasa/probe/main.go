// Command kasa-probe discovers Kasa smart plugs on the local network
// and prints each device's ID, alias, model, IP, and relay state. It
// exists to confirm a plug's firmware still speaks the legacy
// port-9999 protocol before building on top of it.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	plugs, err := kasa.Discover(ctx)
	if err != nil {
		log.Printf("kasa discovery failed: %v", err)

		return 1
	}

	if len(plugs) == 0 {
		fmt.Println("no Kasa plugs found")

		return 0
	}

	fmt.Printf("%-24s %-24s %-16s %-16s %s\n", "ID", "ALIAS", "MODEL", "IP", "STATE")

	for _, plug := range plugs {
		state := "off"
		if plug.On {
			state = "on"
		}

		fmt.Printf(
			"%-24s %-24s %-16s %-16s %s\n",
			plug.ID,
			plug.Alias,
			plug.Model,
			plug.IP,
			state,
		)
	}

	return 0
}
