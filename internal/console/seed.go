package console

import (
	"vesselflow/internal/ns"
)

// SeedDemo loads a demo port, berths, pilots, quota and vessels when the
// store is empty so the console is immediately explorable.
func (s *Server) SeedDemo() error {
	port := ns.Port{ID: "port-nb", Name: "宁波北仑港区", Code: "NGB", Capacity: 6}
	if err := s.ns.RegisterPort(port); err != nil {
		return err
	}
	zone := ns.Zone{ID: "zone-1", PortID: port.ID, Name: "一期码头"}
	if err := s.ns.RegisterZone(zone); err != nil {
		return err
	}
	berths := []ns.Berth{
		{ID: "berth-101", PortID: port.ID, ZoneID: zone.ID, Code: "NB-101", Name: "一期 1 号泊位", LengthM: 320, DraftLimitM: 13.5},
		{ID: "berth-102", PortID: port.ID, ZoneID: zone.ID, Code: "NB-102", Name: "一期 2 号泊位", LengthM: 300, DraftLimitM: 12.8},
	}
	for _, b := range berths {
		if err := s.ns.RegisterBerth(b); err != nil {
			return err
		}
	}
	if _, err := s.windows.Publish(zone.ID, 28, 800, 13.5); err != nil {
		return err
	}
	if err := s.windows.Refresh(); err != nil {
		return err
	}
	if err := s.quotas.Configure(port.ID, 6); err != nil {
		return err
	}
	pilots := []struct{ name, license, rank string }{
		{"陈海峰", "PL-1001", "高级引航员"},
		{"林志远", "PL-1002", "一级引航员"},
	}
	for _, p := range pilots {
		if _, err := s.RegisterPilot(p.name, p.license, p.rank); err != nil {
			return err
		}
	}
	_, err := s.RegisterVessel(RegisterRequest{
		Name:      "华祥号",
		IMO:       "IMO9301234",
		CallSign:  "BZHU",
		PortID:    port.ID,
		BerthCode: "NB-101",
		DraftM:    11.8,
		DWT:       48000,
	})
	return err
}
