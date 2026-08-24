package vessel

import (
	"fmt"

	"github.com/google/uuid"

	"vesselflow/internal/audit"
)

// Apply checks the in-port quota before persisting the application and only
// records the audit success event after the application is durable.
func (s *Service) Apply(req ApplyRequest) (Application, error) {
	app := Application{
		ID:        uuid.NewString(),
		VesselID:  req.VesselID,
		PortID:    req.PortID,
		BerthCode: req.BerthCode,
		ETA:       req.ETA,
		ETD:       req.ETD,
		Cargo:     req.Cargo,
		DraftM:    req.DraftM,
		Status:    "accepted",
		CreatedAt: s.clock.Now(),
	}
	if err := s.quota.Check(req.PortID, 1); err != nil {
		return Application{}, err
	}
	if err := s.WriteApplication(app); err != nil {
		return Application{}, err
	}
	if err := s.audit.RecordSuccess(audit.Event{
		ID:       uuid.NewString(),
		Type:     "application_accepted",
		EntityID: app.ID,
		PortID:   req.PortID,
		Message:  fmt.Sprintf("application %s accepted", app.ID),
		At:       s.clock.Now(),
	}); err != nil {
		return Application{}, err
	}
	return app, nil
}
