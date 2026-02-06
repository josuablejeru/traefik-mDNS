package main

import (
	"fmt"
	"net"
	"time"

	"github.com/josuablejeru/traefik-mDNS/internal/mdns"
	"github.com/josuablejeru/traefik-mDNS/internal/traefik"
)

func main() {
	// The default Traefik API endpoint for HTTP routers
	SERVICE_BASE_IP := "192.168.0.162"
	SERVICE_BROADCASTING_IP := net.ParseIP(SERVICE_BASE_IP)
	traefikBaseUrl := "http://mediaserver.local:8080"

	fmt.Println("Starting Traefik mDNS Broadcaster...")

	manager := mdns.NewMdnsManager(SERVICE_BROADCASTING_IP)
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
