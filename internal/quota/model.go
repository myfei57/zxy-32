package quota

import "time"

// Config defines the in-port vessel capacity for one port.
type Config struct {
	PortID    string    `json:"port_id"`
	Limit     int       `json:"limit"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Usage tracks how many vessels currently occupy the port.
type Usage struct {
	PortID    string    `json:"port_id"`
	Current   int       `json:"current"`
	UpdatedAt time.Time `json:"updated_at"`
}
