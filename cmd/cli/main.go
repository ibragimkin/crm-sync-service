package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v2"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	app := &cli.App{
		Name:  "cli",
		Usage: "Launches N worker processes using exec",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:     "workers",
				Aliases:  []string{"w"},
				Usage:    "Number of workers to launch",
				Required: true,
			},
			&cli.PathFlag{
				Name: "path",

				Aliases:  []string{"p", "wp"},
				Usage:    "Path to worker binary",
				Required: false, // По умолчанию - текущая папка
			},
		},
		Action: func(c *cli.Context) error {
			numWorkers := c.Int("workers")
			if numWorkers <= 0 {
				return fmt.Errorf("number of workers must be greater than 0")
			}
			path := c.Path("path")
			if path == "" {
				path = "./worker"
			}

			for i := 0; i < numWorkers; i++ {
				cmd := exec.Command(path)

				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr

				if err := cmd.Start(); err != nil {
					return fmt.Errorf("failed to start worker %d: %v", i, err)
				}

				fmt.Printf("Started worker %d\n", i)
			}

			return nil
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	select {
	case <-ctx.Done():
		return
	}

}
