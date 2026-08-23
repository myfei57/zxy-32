package audit

import "vesselflow/internal/store"

// LogPath returns the append-only audit log location.
func (s *Service) LogPath() string {
	return s.store.Join("audit", "events.jsonl")
}

func (s *Service) appendEvent(ev Event) error {
	return store.AppendLog(s.LogPath(), ev)
}
