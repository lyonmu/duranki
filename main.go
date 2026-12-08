package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
	"github.com/lyonmu/duranki/internal/cmd"
	"github.com/lyonmu/duranki/internal/global"
	"github.com/lyonmu/gopkg/version"
)

func main() {
	kong.Parse(&global.Cfg,
		kong.Name("duranki"),
		kong.Description("Duranki is a configuration-driven, multi-protocol VPN engine written in Go."),
		kong.UsageOnError(),
		kong.HelpOptions{
			Compact: true,
			Summary: true,
		},
	)
	if global.Cfg.Version {
		fmt.Println(version.Print("duranki"))
		os.Exit(0)
	}

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "duranki exited with error: %v\n", err)
		os.Exit(1)
	}
}
