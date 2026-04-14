package main

import (
	"fmt"
	deleteAction "github.com/Thomashighbaugh/banished/pkg/actions/delete"
	donotsellAction "github.com/Thomashighbaugh/banished/pkg/actions/donotsell"
	listAction "github.com/Thomashighbaugh/banished/pkg/actions/list"
	requestAction "github.com/Thomashighbaugh/banished/pkg/actions/request"
	updateregistryAction "github.com/Thomashighbaugh/banished/pkg/actions/update-registry"
	"github.com/Thomashighbaugh/banished/pkg/config"
	"github.com/Thomashighbaugh/banished/pkg/version"
	"github.com/analogj/go-util/utils"
	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"
	"log"
	"os"
	"strings"
	"time"
)

var goos string
var goarch string

func main() {

	configuration, err := config.Create()
	if err != nil {
		fmt.Printf("FATAL: %+v\n", err)
		os.Exit(1)
	}
	//we're going to load the config file manually, since we need to validate it.
	_ = configuration.ReadConfig("config.yaml") // Find and read the config file if it exists

	app := &cli.App{
		Name:     "banished",
		Usage:    "Send CCPA data privacy requests to California data brokers. Tell them to banish your data from their systems.",
		Version:  version.VERSION,
		Compiled: time.Now(),

		Action: func(c *cli.Context) error {
			//if triggered without any parameters, assume we want to start the GUI.
			//TODO, dtermine what happens when triggered via the commandline in a docker container.
			//return gui.Start()
			return nil
		},
		Authors: []cli.Author{
			cli.Author{
				Name:  "Thomas Leon Highbaugh",
				Email: "thighbaugh@zoho.com",
			},
		},
		Before: func(c *cli.Context) error {

			capsuleUrl := "Thomashighbaugh/banished"

			versionInfo := fmt.Sprintf("%s.%s-%s\n", goos, goarch, version.VERSION)

			subtitle := capsuleUrl + utils.LeftPad2Len(versionInfo, " ", 53-len(capsuleUrl))
			fmt.Fprintf(c.App.Writer, subtitle)

			// Auto-update registry for applicable commands (not for update-registry itself)
			cmdName := ""
			if len(c.Args()) > 0 {
				cmdName = c.Args().Get(0)
			}

			if cmdName != "update-registry" && cmdName != "" && shouldUpdateRegistry() {
				actionLogger := logrus.WithFields(logrus.Fields{
					"type": "auto-update-registry",
				})

				action, err := updateregistryAction.New(actionLogger, configuration)
				if err != nil {
					// Don't fail completely, just warn
					fmt.Printf("Warning: Failed to auto-update registry: %v\n", err)
				} else {
					fmt.Println("Auto-updating data broker registry...")
					if err := action.Start(); err != nil {
						fmt.Printf("Warning: Registry auto-update failed: %v\n", err)
					}
					fmt.Println()
				}
			}

			return nil
		},

		Commands: []cli.Command{
			{
				Name:  "update-registry",
				Usage: "Update organization data from California data broker registry",
				Action: func(c *cli.Context) error {

					actionLogger := logrus.WithFields(logrus.Fields{
						"type": "update-registry",
					})

					if c.IsSet("dry-run") {
						configuration.Set("action.dry-run", c.Bool("dry-run"))
					}

					if c.IsSet("debug") || configuration.GetBool("debug") {
						logrus.SetLevel(logrus.DebugLevel)
					} else {
						logrus.SetLevel(logrus.InfoLevel)
					}

					action, err := updateregistryAction.New(actionLogger, configuration)
					if err != nil {
						return err
					}
					return action.Start()
				},

				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "dry-run",
						Usage: "Dry run mode",
					},
					&cli.BoolFlag{
						Name:  "debug",
						Usage: "Enable debug logging",
					},
				},
			},
			{
				Name:  "list",
				Usage: "List all known data brokers that store your personal information",
				Action: func(c *cli.Context) error {

					actionLogger := logrus.WithFields(logrus.Fields{
						"type": "list",
					})

					if c.IsSet("org-type") {
						configuration.Set("action.org-type", c.String("org-type"))
					}
					if c.IsSet("org-id") {
						configuration.Set("action.org-id", c.String("org-id"))
					}

					if c.IsSet("start-from-letter") {
						configuration.Set("action.start-from-letter", c.String("start-from-letter"))
					}

					if c.IsSet("dry-run") {
						configuration.Set("action.dry-run", c.Bool("dry-run"))
					}
					//
					if configuration.GetBool("debug") {
						logrus.SetLevel(logrus.DebugLevel)
					} else {
						logrus.SetLevel(logrus.InfoLevel)
					}

					action, err := listAction.New(actionLogger, configuration)
					if err != nil {
						return err
					}
					return action.Start()
				},

				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "org-type",
						Usage: "Filter by organization type",
					},
					&cli.StringFlag{
						Name:  "org-id",
						Usage: "Filter by organization id",
					},
					&cli.StringFlag{
						Name:  "start-from-letter",
						Usage: "Start processing from companies beginning with this letter (A-Z)",
					},
					&cli.BoolFlag{
						Name:  "dry-run",
						Usage: "Dry run mode",
					},

					&cli.BoolFlag{
						Name:  "debug",
						Usage: "Enable debug logging",
					},
				},
			},

			{
				Name:  "request",
				Usage: "Request a copy of your personal information from data brokers",
				Action: func(c *cli.Context) error {

					actionLogger := logrus.WithFields(logrus.Fields{
						"type": "request",
					})

					if c.IsSet("org-type") {
						configuration.Set("action.org-type", c.String("org-type"))
					}
					if c.IsSet("org-id") {
						configuration.Set("action.org-id", c.String("org-id"))
					}

					if c.IsSet("start-from-letter") {
						configuration.Set("action.start-from-letter", c.String("start-from-letter"))
					}

					if c.IsSet("dry-run") {
						configuration.Set("action.dry-run", c.Bool("dry-run"))
					}
					//
					if configuration.GetBool("debug") {
						logrus.SetLevel(logrus.DebugLevel)
					} else {
						logrus.SetLevel(logrus.InfoLevel)
					}

					action, err := requestAction.New(actionLogger, configuration)
					if err != nil {
						return err
					}
					return action.Start()
				},

				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "org-type",
						Usage: "Filter by organization type",
					},
					&cli.StringFlag{
						Name:  "org-id",
						Usage: "Filter by organization id",
					},
					&cli.StringFlag{
						Name:  "start-from-letter",
						Usage: "Start processing from companies beginning with this letter (A-Z)",
					},
					&cli.BoolFlag{
						Name:  "dry-run",
						Usage: "Dry run mode",
					},

					&cli.BoolFlag{
						Name:  "debug",
						Usage: "Enable debug logging",
					},
				},
			},

			{
				Name:  "delete",
				Usage: "Request the deletion of your personal information from data brokers",
				Action: func(c *cli.Context) error {

					actionLogger := logrus.WithFields(logrus.Fields{
						"type": "delete",
					})

					if c.IsSet("org-type") {
						configuration.Set("action.org-type", c.String("org-type"))
					}
					if c.IsSet("org-id") {
						configuration.Set("action.org-id", c.String("org-id"))
					}

					if c.IsSet("start-from-letter") {
						configuration.Set("action.start-from-letter", c.String("start-from-letter"))
					}

					if c.IsSet("dry-run") {
						configuration.Set("action.dry-run", c.Bool("dry-run"))
					}
					//
					if configuration.GetBool("debug") {
						logrus.SetLevel(logrus.DebugLevel)
					} else {
						logrus.SetLevel(logrus.InfoLevel)
					}

					action, err := deleteAction.New(actionLogger, configuration)
					if err != nil {
						return err
					}
					return action.Start()
				},

				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "org-type",
						Usage: "Filter by organization type",
					},
					&cli.StringFlag{
						Name:  "org-id",
						Usage: "Filter by organization id",
					},
					&cli.StringFlag{
						Name:  "start-from-letter",
						Usage: "Start processing from companies beginning with this letter (A-Z)",
					},
					&cli.BoolFlag{
						Name:  "dry-run",
						Usage: "Dry run mode",
					},

					&cli.BoolFlag{
						Name:  "debug",
						Usage: "Enable debug logging",
					},
				},
			},
			{
				Name:  "donotsell",
				Usage: "Request that data brokers restrict the collection & sale of your personal information",
				Action: func(c *cli.Context) error {

					actionLogger := logrus.WithFields(logrus.Fields{
						"type": "donotsell",
					})

					if c.IsSet("org-type") {
						configuration.Set("action.org-type", c.String("org-type"))
					}
					if c.IsSet("org-id") {
						configuration.Set("action.org-id", c.String("org-id"))
					}

					if c.IsSet("start-from-letter") {
						configuration.Set("action.start-from-letter", c.String("start-from-letter"))
					}

					if c.IsSet("dry-run") {
						configuration.Set("action.dry-run", c.Bool("dry-run"))
					}
					//
					if configuration.GetBool("debug") {
						logrus.SetLevel(logrus.DebugLevel)
					} else {
						logrus.SetLevel(logrus.InfoLevel)
					}

					action, err := donotsellAction.New(actionLogger, configuration)
					if err != nil {
						return err
					}
					return action.Start()
				},

				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "org-type",
						Usage: "Filter by organization type",
					},
					&cli.StringFlag{
						Name:  "org-id",
						Usage: "Filter by organization id",
					},
					&cli.BoolFlag{
						Name:  "dry-run",
						Usage: "Dry run mode",
					},

					&cli.BoolFlag{
						Name:  "debug",
						Usage: "Enable debug logging",
					},
				},
			},
		},
	}

	err = app.Run(os.Args)
	if err != nil {
		log.Fatal(color.HiRedString("ERROR: %v", err))
	}
}

// shouldUpdateRegistry determines if the data broker registry should be auto-updated
// Returns true if the registry is older than 7 days or doesn't exist
func shouldUpdateRegistry() bool {
	// Check if any organization file exists that was recently created from the registry
	// Look for files with "last_updated" field from within the last week
	dataDir := "./data/organizations"

	// If directory doesn't exist, we definitely need to update
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		return true
	}

	// Simple heuristic: if we haven't run update in the last 7 days, do it
	// This is a basic implementation - could be enhanced with a timestamp file
	files, err := os.ReadDir(dataDir)
	if err != nil || len(files) == 0 {
		return true
	}

	// Check modification time of a sample of organization files
	// If most are older than 7 days, trigger update
	const maxAge = 7 * 24 * time.Hour
	oldFiles := 0
	totalChecked := 0

	for i, file := range files {
		if i >= 10 { // Check up to 10 files as a sample
			break
		}
		if !strings.HasSuffix(file.Name(), ".yaml") {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		totalChecked++
		if time.Since(info.ModTime()) > maxAge {
			oldFiles++
		}
	}

	// If more than half the sampled files are old, trigger update
	return totalChecked > 0 && oldFiles > totalChecked/2
}
