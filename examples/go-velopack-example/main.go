package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/paolobelluticm/go-velopack/velopack"
)

var catch_early_logs []string

func init() {
	velopack.Run(velopack.App{
		AutoApplyOnStartup: true,
		Logger: func(level, message string) {
			logMessage := fmt.Sprintf("%s: %s", level, message)
			catch_early_logs = append(catch_early_logs, logMessage)
			fmt.Println(logMessage)
		},
	})
}

func main() {
	fmt.Println("=== Velopack Update Manager ===")
	fmt.Println("\nInitialization logs:")
	for _, log := range catch_early_logs {
		fmt.Println(log)
	}

	manager, err := velopack.NewUpdateManager(os.Getenv("RELEASES_DIR"))
	if err != nil {
		fmt.Printf("Error initializing update manager: %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	var latest *velopack.UpdateInfo

	for {
		fmt.Println("\n--- Menu ---")
		fmt.Println("1. Check for updates")
		fmt.Println("2. Download updates")
		fmt.Println("3. Apply updates and restart")
		fmt.Println("4. Exit")
		fmt.Print("Select option: ")

		if !scanner.Scan() {
			break
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Println("\nChecking for updates...")
			var err error
			latest, _, err = manager.CheckForUpdates()
			if err != nil {
				fmt.Printf("Error checking for updates: %v\n", err)
				continue
			}
			if latest != nil {
				fmt.Printf("Update available: %v\n", latest)
			} else {
				fmt.Println("No updates available")
			}

		case "2":
			if latest == nil {
				fmt.Println("No update available. Check for updates first.")
				continue
			}
			fmt.Println("\nDownloading updates...")
			err := manager.DownloadUpdates(latest, func(progress uint) {
				fmt.Printf("Download progress: %d%%\n", progress)
			})
			if err != nil {
				fmt.Printf("Error downloading updates: %v\n", err)
				continue
			}
			fmt.Println("Download complete!")

		case "3":
			if latest == nil {
				fmt.Println("No update available. Check for updates first.")
				continue
			}
			fmt.Println("\nApplying updates and restarting...")
			if err := manager.ApplyUpdatesAndRestart(latest); err != nil {
				fmt.Printf("Error applying updates: %v\n", err)
				continue
			}

		case "4":
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
