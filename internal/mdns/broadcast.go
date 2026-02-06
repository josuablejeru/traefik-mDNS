package mdns

import (
	"fmt"
	"net"
	"sync"

	"github.com/hashicorp/mdns"
)

// MdnsManager handles the lifecycle of mDNS broadcasts
type MdnsManager struct {
	mu       sync.Mutex
	active   map[string]*mdns.Server
	serverIP net.IP
}

func NewMdnsManager(ip net.IP) *MdnsManager {
	return &MdnsManager{
		active:   make(map[string]*mdns.Server),
		serverIP: ip,
	}
}

// Sync takes the list of hosts from Traefik and ensures mDNS matches
func (m *MdnsManager) Sync(hosts []string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Track which hosts we see in this current sync
	currentHosts := make(map[string]bool)

	for _, host := range hosts {
		currentHosts[host] = true
		if _, running := m.active[host]; !running {
			fmt.Printf("📢 Broadcasting: http://%s\n", host)
			s, err := m.startBroadcast(host)
			if err != nil {
				fmt.Printf("❌ Failed to broadcast %s: %v\n", host, err)
				continue
			}
			m.active[host] = s
		}
	}

	// Cleanup: Stop broadcasting hosts that no longer exist in Traefik
	for host, server := range m.active {
		if !currentHosts[host] {
			fmt.Printf("🛑 Stopping broadcast: %s\n", host)
			server.Shutdown()
			delete(m.active, host)
		}
	}
}

func (m *MdnsManager) startBroadcast(host string) (*mdns.Server, error) {
	// Setup the mDNS service info
	// Parameters: Name, Service Type, Domain, Hostname, Port, IPs, Text
	service, err := mdns.NewMDNSService(
		host,                 // Instance name (e.g., sonarr.mediaserver.local)
		"_http._tcp",         // Service type
		"local.",             // Domain
		host+".",             // Hostname
		80,                   // Port (Traefik's entrypoint)
		[]net.IP{m.serverIP}, // The IP of your Traefik server
		[]string{"treafik-mDNS"},
	)
	if err != nil {
		return nil, err
	}

	// Create and return the server
	return mdns.NewServer(&mdns.Config{Zone: service})
}
