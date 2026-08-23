package vessel

import "time"

// State is the lifecycle position of a vessel.
type State string

const (
	StateInTransit State = "in_transit"
	StateInPort    State = "in_port"
	StateDeparted  State = "departed"
)

// Vessel is a registered ship with its current state.
type Vessel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IMO       string    `json:"imo"`
	CallSign  string    `json:"call_sign"`
	PortID    string    `json:"port_id"`
	BerthCode string    `json:"berth_code"`
	DraftM    float64   `json:"draft_m"`
	DWT       int       `json:"dwt"`
	State     State     `json:"state"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Application is an accepted berthing application.
type Application struct {
	ID        string    `json:"id"`
	VesselID  string    `json:"vessel_id"`
	PortID    string    `json:"port_id"`
	BerthCode string    `json:"berth_code"`
	ETA       time.Time `json:"eta"`
	ETD       time.Time `json:"etd"`
	Cargo     string    `json:"cargo"`
	DraftM    float64   `json:"draft_m"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// ApplyRequest is the input for a berthing application.
type ApplyRequest struct {
	VesselID  string    `json:"vessel_id"`
	PortID    string    `json:"port_id"`
	BerthCode string    `json:"berth_code"`
	ETA       time.Time `json:"eta"`
	ETD       time.Time `json:"etd"`
	Cargo     string    `json:"cargo"`
	DraftM    float64   `json:"draft_m"`
}
