package pilot

import "vesselflow/internal/store"

// Finalize writes the pilotage report file first and only then marks the
// report done, so a failed file write never leaves a done-but-empty report.
func (s *Service) Finalize(jobID string, content []byte) (Report, error) {
	job, err := s.LoadJob(jobID)
	if err != nil {
		return Report{}, err
	}
	report := Report{
		ID:          "report-" + jobID,
		JobID:       job.ID,
		VesselName:  job.VesselName,
		BerthCode:   job.BerthCode,
		ContentPath: s.ReportFilePath("report-" + jobID),
		Done:        true,
		CreatedAt:   s.clock.Now(),
	}
	// Persist the report content first. Only once it is durably on disk do we
	// write the done marker, so a failed content write never leaves a
	// done-but-empty report for the page to serve as a zero-byte download.
	if _, err := s.WriteReportFile(report.ID, content); err != nil {
		return Report{}, err
	}
	if err := store.WriteJSONAtomic(s.store.Join("pilot", "reports", report.ID+".json"), report); err != nil {
		return Report{}, err
	}
	return report, nil
}

// Report returns the report metadata of a job.
func (s *Service) Report(jobID string) (Report, error) {
	var report Report
	if err := store.ReadJSON(s.store.Join("pilot", "reports", "report-"+jobID+".json"), &report); err != nil {
		return Report{}, err
	}
	return report, nil
}

// ReadReportFile returns the persisted report content.
func (s *Service) ReadReportFile(reportID string) ([]byte, error) {
	path := s.ReportFilePath(reportID)
	return store.ReadBytes(path)
}

// Completed reports are those whose done marker and file both exist.
func (s *Service) Completed() ([]Report, error) {
	return s.listReports(true)
}
