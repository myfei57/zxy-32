package tug

// ErrAlreadyConfirmed is returned when a retry finds the task confirmed.
var ErrAlreadyConfirmed = errAlreadyConfirmed

// Retry re-delivers a tug task only when the confirmation record is absent,
// so an already-confirmed task is never dispatched a second time.
func (s *Service) Retry(taskID string) (DispatchRecord, error) {
	confirmed, err := s.HasConfirmation(taskID)
	if err != nil {
		return DispatchRecord{}, err
	}
	if confirmed {
		return DispatchRecord{}, errAlreadyConfirmed
	}
	return s.Dispatch(taskID)
}
