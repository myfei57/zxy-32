package ns

// Port is a port operating a set of zones and berths.
type Port struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Code     string   `json:"code"`
	ZoneIDs  []string `json:"zone_ids"`
	Capacity int      `json:"capacity"`
}

// Zone groups berths inside a port.
type Zone struct {
	ID       string   `json:"id"`
	PortID   string   `json:"port_id"`
	Name     string   `json:"name"`
	BerthIDs []string `json:"berth_ids"`
}

// Berth is a single berthing position with a draft limit.
type Berth struct {
	ID          string  `json:"id"`
	PortID      string  `json:"port_id"`
	ZoneID      string  `json:"zone_id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	LengthM     int     `json:"length_m"`
	DraftLimitM float64 `json:"draft_limit_m"`
}
