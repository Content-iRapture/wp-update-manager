package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"

	"github.com/joho/godotenv"
)

const version = "0.1.7"

// const domain = "elliott.irapture.com"
// const instance = "400"
const prefix = "wp-managed-backup"
const description = "From: WP Managed Updates"

type Plugin struct {
	Name          string `json:"name"`
	Update        any    `json:"update"`
	Version       string `json:"version"`
	UpdateVersion string `json:"update_version"`
}

func main() {
	fmt.Printf("%s\n", version)
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Could not find .env: %v", err)
	}

	configPath := os.Getenv("CONFIG_PATH")
	fmt.Println(configPath)
	settings, err := getConfig(configPath)

	if err != nil {
		log.Fatalf("Error getting settings: %v", err)
	} else {
		fmt.Printf("Settings: %v\n", settings)
	}
	for i, _ := range settings.Domains {
		domain := settings.Domains[i]
		instance := settings.Codes[i]
		cmd := exec.Command("plesk", "bin", "pleskbackup", "--domains-name", domain, "--incremental", "-prefix", prefix, "-description", description)
		out, err := cmd.Output()

		if err != nil {
			fmt.Printf("Out: %s\n", out)
			log.Fatalf("Error: %v\n", err)
		} else {
			fmt.Printf("Out: %s\n", out)
		}

		cmd = exec.Command("plesk", "ext", "wp-toolkit", "--wp-cli", "-instance-id", instance, "--", "plugin", "list", "--format=json", "--fields=name,status,update,version,update_version")
		out, err = cmd.Output()

		if err != nil {
			log.Fatalf("Error: %v\n", err)
		}

		var plugins []Plugin
		reader := bytes.NewReader(out)
		decoder := json.NewDecoder(reader)
		err = decoder.Decode(&plugins)

		if err != nil {
			log.Fatalf("Error: %v\n", err)
		}

		fmt.Println("------- Plugin List --------")
		for _, plugin := range plugins {
			fmt.Printf("Name: '%s'\n\t?Update: '%s'\n\tVersion: '%s'\n\tUpdate Version: '%s'\n\tUpdate Available: '%t'\n",
				plugin.Name,
				plugin.Update,
				plugin.Version,
				plugin.UpdateVersion,
				plugin.UpdateAvailable(),
			)

			// UpdateAvailable & UpdateUnavailable are not exhaustive
			// !UpdateAvailable() & !UpdateUnavailable can be true
			// therefore !UpdateAvailable() does not imply UpdateUnavailable()
			if plugin.UpdateAvailable() {
				cmd := exec.Command("plesk", "ext", "wp-toolkit", "--wp-cli", "-instance-id", "400", "--", "plugin", "update", plugin.Name)
				out, err := cmd.Output()

				if err != nil {
					// TODO: this should rollback
					err2 := restore(domain)
					if err2 != nil {
						log.Fatalf("Error durring restore: %v\n\t- occured during error: %v",
							err2,
							err,
						)
					}
					log.Fatalf("Error: %v\n", err)
				}

				// query string to bypass WP rocket cache
				res, err := http.Get(fmt.Sprintf("https://%s/?plugin=%s", domain, plugin.Name))

				if err != nil {
					err2 := restore(domain)
					if err2 != nil {
						log.Fatalf("Error durring restore: %v\n\t- occured during error: %v",
							err2,
							err,
						)
					}
					log.Fatalf("Error: %v\n", err)
				}

				if res.StatusCode != http.StatusOK {
					err2 := restore(domain)
					if err2 != nil {
						log.Fatalf("Error durring restore: %v\n\t- occured during error: %v",
							err2,
							err,
						)
					}
					log.Fatalf("Error: %s\nRestored.\n", res.Status)
				}

				fmt.Printf("\tPLUGIN UPDATE TEXT: %s\n", out)
			}
		}
		fmt.Println("----- Plugin List End ------")

	}
}

// plesk ext wp-toolkit --list \
// | grep "https://"+domain    \
// | grep -v "https://"+domain+"/"
// I cannot explain why I would use *Settings or Settings here, TODO
func (s *Settings) findInstallations() (map[string]string, error) {
	installationPair := make(map[string]string, len(s.Domains))
	for _, domain := range s.Domains {
		installation := exec.Command(
			"sh",
			"plesk", "ext", "wp-toolkit", "--list", "|",
			"grep", "https://\"$1\"", "|",
			"grep", "-v", "https://\"$1\"/",
			"sh",
			domain,
		)
		if _, err := installation.Output(); err != nil {
			return map[string]string{}, err
		}
	}

	return installationPair, nil
}

func restore(d string) error {

	restore := exec.Command(
		"sh",
		"-c",
		`plesk bin pleskrestore --restore "$(ls -t /var/lib/psa/dumps/domains/"$1"/*.xml | grep "$2" | head -1)" -level domains`,
		"sh",
		d,
		prefix,
	)

	if err := restore.Run(); err != nil {
		return err
	}

	return nil
}

func (p Plugin) UpdateAvailable() bool {
	s, _ := p.Update.(string)
	return s == "available"
}

/* For later
func (p Plugin) UpdateUnavailable() bool {
	s, _ := p.Update.(string)
	return s == "unavailable"
}
*/
