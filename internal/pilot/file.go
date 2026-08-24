package pilot

import (
	"fmt"

	"vesselflow/internal/store"
)

// ReportFilePath returns the persisted location of a report file.
func (s *Service) ReportFilePath(reportID string) string {
	return s.store.Join("pilot", "files", reportID+".txt")
}

// WriteReportFile durably writes the report content and returns its path.
func (s *Service) WriteReportFile(reportID string, content []byte) (string, error) {
	if reportID == "" {
		return "", fmt.Errorf("report id is required")
	}
	path := s.ReportFilePath(reportID)
	if err := store.WriteBytesAtomic(path, content); err != nil {
		return "", err
	}
	return path, nil
}
