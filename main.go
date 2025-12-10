package main 

import (
	"fmt"
	"os"
	"log"

	"github.com/urfave/cli/v2"
)

func main(){
	app := &cli.App{
		Name:"SiteHealthChecker",
		Usage:"Tiny tool to check a site is live or not",
		Flags:[]cli.Flag{
			&cli.StringFlag{
				Name: "domain",
				Aliases: []string{"d"},
				Usage: "Domain name to check.",
				Required: true,
			},
			&cli.StringFlag{
				Name:"port",
				Aliases: []string{"p"},
				Usage: "Port num to check.",
				Required: false,
			},
		},
		Action: func(c *cli.Context) error{
			port:=c.String("port")
			if c.String("port") == "" {
				port = "80"
			}

			status:=Check(c.String("domain"), port)
			fmt.Println(status)
			return nil
		},
	}

	err := app.Run(os.Args)
	if err!= nil { log.Fatal(err) }
}