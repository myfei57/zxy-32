package ns

import (
	"fmt"

	"vesselflow/internal/store"
)

// Registry persists the port/zone/berth namespace.
type Registry struct {
	store *store.Root
}

// NewRegistry returns a namespace registry backed by root.
func NewRegistry(root *store.Root) *Registry {
	return &Registry{store: root}
}

// RegisterPort persists a port.
func (r *Registry) RegisterPort(p Port) error {
	if p.ID == "" || p.Code == "" || p.Name == "" {
		return fmt.Errorf("port id, code and name are required")
	}
	return store.WriteJSONAtomic(r.store.Join("ns", "ports", p.ID+".json"), p)
}

// RegisterZone persists a zone and links it to its port.
func (r *Registry) RegisterZone(z Zone) error {
	if z.ID == "" || z.PortID == "" || z.Name == "" {
		return fmt.Errorf("zone id, port and name are required")
	}
	if err := store.WriteJSONAtomic(r.store.Join("ns", "zones", z.ID+".json"), z); err != nil {
		return err
	}
	port, err := r.Port(z.PortID)
	if err != nil {
		return err
	}
	port.ZoneIDs = appendUnique(port.ZoneIDs, z.ID)
	return store.WriteJSONAtomic(r.store.Join("ns", "ports", port.ID+".json"), port)
}

// RegisterBerth persists a berth and links it to its zone.
func (r *Registry) RegisterBerth(b Berth) error {
	if b.ID == "" || b.ZoneID == "" || b.Code == "" || b.Name == "" {
		return fmt.Errorf("berth id, zone, code and name are required")
	}
	if err := store.WriteJSONAtomic(r.store.Join("ns", "berths", b.ID+".json"), b); err != nil {
		return err
	}
	zone, err := r.Zone(b.ZoneID)
	if err != nil {
		return err
	}
	zone.BerthIDs = appendUnique(zone.BerthIDs, b.ID)
	return store.WriteJSONAtomic(r.store.Join("ns", "zones", zone.ID+".json"), zone)
}

// Port loads a port by id.
func (r *Registry) Port(id string) (Port, error) {
	var p Port
	if err := store.ReadJSON(r.store.Join("ns", "ports", id+".json"), &p); err != nil {
		return Port{}, err
	}
	return p, nil
}

// Zone loads a zone by id.
func (r *Registry) Zone(id string) (Zone, error) {
	var z Zone
	if err := store.ReadJSON(r.store.Join("ns", "zones", id+".json"), &z); err != nil {
		return Zone{}, err
	}
	return z, nil
}

// Berth loads a berth by id.
func (r *Registry) Berth(id string) (Berth, error) {
	var b Berth
	if err := store.ReadJSON(r.store.Join("ns", "berths", id+".json"), &b); err != nil {
		return Berth{}, err
	}
	return b, nil
}

func appendUnique(items []string, value string) []string {
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}
