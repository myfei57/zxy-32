package vessel

import "vesselflow/internal/store"

// VesselPath returns the persisted location of a vessel.
func (s *Service) VesselPath(id string) string {
	return s.store.Join("vessels", id+".json")
}

// ApplicationPath returns the persisted location of an application.
func (s *Service) ApplicationPath(id string) string {
	return s.store.Join("applications", id+".json")
}

// SaveVessel persists the vessel record.
func (s *Service) SaveVessel(v Vessel) error {
	return store.WriteJSONAtomic(s.VesselPath(v.ID), v)
}

// LoadVessel reads the vessel record from durable storage.
func (s *Service) LoadVessel(id string) (Vessel, error) {
	var v Vessel
	if err := store.ReadJSON(s.VesselPath(id), &v); err != nil {
		return Vessel{}, err
	}
	return v, nil
}

// WriteApplication persists an accepted application.
func (s *Service) WriteApplication(a Application) error {
	return store.WriteJSONAtomic(s.ApplicationPath(a.ID), a)
}

// LoadApplication reads an application record.
func (s *Service) LoadApplication(id string) (Application, error) {
	var a Application
	if err := store.ReadJSON(s.ApplicationPath(id), &a); err != nil {
		return Application{}, err
	}
	return a, nil
}
