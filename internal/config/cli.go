package config

import (
	"fmt"
	"net"
	"strconv"
)

type Cli struct {
	Version      bool      `name:"version" short:"v" long:"version" help:"Print version information and exit" default:"false"`
	Port         uint16    `name:"port" short:"p" long:"port" help:"Port to listen on" default:"9024"`
	Host         string    `name:"host" help:"IP address to listen on; use 0.0.0.0 to allow remote access" default:"127.0.0.1"`
	Debug        bool      `name:"debug" short:"d" long:"debug" help:"Enable debug mode" default:"false"`
	RouterPrefix string    `name:"router-prefix" short:"r" long:"router-prefix" help:"Router prefix for the application" default:"/duranki/api"`
	LogInfo      LogConfig `embed:"" prefix:"log." mapstructure:"log" json:"log" yaml:"log"`
}

func (c *Cli) Validate() error {
	if net.ParseIP(c.Host) == nil {
		return fmt.Errorf("--host must be a valid IPv4 or IPv6 address")
	}
	return nil
}

func (c *Cli) ListenAddress() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port)))
}
