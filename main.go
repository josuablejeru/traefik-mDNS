package main

import (
	"fmt"
	"net"
	"os"
	"time"

	"github.com/josuablejeru/traefik-mDNS/internal/mdns"
	"github.com/josuablejeru/traefik-mDNS/internal/traefik"
)

func main() {
	treafikBaseIp, isEmpty := os.LookupEnv("TREAFIK_IP")
	if isEmpty == false {
		panic("TREAFIK_IP environment variable is required")
	}
	traefikBaseUrl := "http://" + treafikBaseIp + ":8080"

	manager := mdns.NewMdnsManager(net.ParseIP(treafikBaseIp))
	traefikClient := traefik.NewTraefikClient(traefikBaseUrl)

	ticker := time.NewTicker(30 * time.Second)
	for ; ; <-ticker.C {
		hosts, err := traefikClient.FetchTraefikHosts()
		if err != nil {
			fmt.Printf("Error fetching from Traefik: %v\n", err)
			continue
		}
		manager.Sync(hosts)
	}
}
