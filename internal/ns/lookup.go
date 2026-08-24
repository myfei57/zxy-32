package ns

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// ResolveBerth returns a berth together with its zone and port.
func (r *Registry) ResolveBerth(id string) (Berth, Zone, Port, error) {
	b, err := r.Berth(id)
	if err != nil {
		return Berth{}, Zone{}, Port{}, err
	}
	z, err := r.Zone(b.ZoneID)
	if err != nil {
		return Berth{}, Zone{}, Port{}, err
	}
	p, err := r.Port(z.PortID)
	if err != nil {
		return Berth{}, Zone{}, Port{}, err
	}
	return b, z, p, nil
}

// BerthByCode finds the berth whose code matches, using the port code prefix.
func (r *Registry) BerthByCode(portID, code string) (Berth, error) {
	port, err := r.Port(portID)
	if err != nil {
		return Berth{}, err
	}
	for _, zoneID := range port.ZoneIDs {
		zone, err := r.Zone(zoneID)
		if err != nil {
			continue
		}
		for _, berthID := range zone.BerthIDs {
			b, err := r.Berth(berthID)
			if err != nil {
				continue
			}
			if b.Code == code {
				return b, nil
			}
		}
	}
	return Berth{}, fmt.Errorf("berth %s not found in port %s", code, portID)
}

// Ports lists all registered ports ordered by code.
func (r *Registry) Ports() ([]Port, error) {
	entries, err := os.ReadDir(r.store.Join("ns", "ports"))
	if err != nil {
		if os.IsNotExist(err) {
			return []Port{}, nil
		}
		return nil, err
	}
	out := []Port{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		p, err := r.Port(id)
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

// Berths lists every berth of a port ordered by code.
func (r *Registry) Berths(portID string) ([]Berth, error) {
	port, err := r.Port(portID)
	if err != nil {
		return nil, err
	}
	out := []Berth{}
	for _, zoneID := range port.ZoneIDs {
		zone, err := r.Zone(zoneID)
		if err != nil {
			continue
		}
		for _, berthID := range zone.BerthIDs {
			b, err := r.Berth(berthID)
			if err != nil {
				continue
			}
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}
