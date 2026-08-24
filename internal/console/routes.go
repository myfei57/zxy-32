package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter wires every console page and API route.
func (s *Server) NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.IndexPage())
	})
	r.Get("/ships", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.ShipsPage(req.URL.Query().Get("port")))
	})
	r.Get("/berths", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.BerthsPage(req.URL.Query().Get("berth")))
	})
	r.Get("/pilotage", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.PilotagePage())
	})
	r.Get("/audit", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.AuditPage(req.URL.Query().Get("port"), queryInt(req, "limit", 100)))
	})

	r.Get("/api/ports", s.handlePorts)
	r.Get("/api/vessels", s.handleListVessels)
	r.Post("/api/vessels", s.handleRegisterVessel)
	r.Get("/api/vessels/overview", s.handleFleetOverview)
	r.Post("/api/vessels/{id}/state", s.handleChangeState)
	r.Post("/api/applications", s.handleApplyApplication)

	r.Get("/api/berths/plans", s.handleListPlans)
	r.Post("/api/berths/plans", s.handleSchedulePlan)
	r.Post("/api/berths/plans/{id}/confirm", s.handleConfirmPlan)
	r.Get("/api/berths/plans/{id}/ack", s.handlePlanAck)
	r.Get("/api/berths/records", s.handleListRecords)
	r.Post("/api/berths/stats", s.handleOpenStatsWindow)
	r.Post("/api/berths/stats/{id}/close", s.handleCloseStatsWindow)

	r.Get("/api/pilots", s.handleListPilots)
	r.Post("/api/pilots", s.handleRegisterPilot)
	r.Get("/api/pilotage/jobs", s.handleListPilotageJobs)
	r.Post("/api/pilotage/jobs", s.handleCreatePilotageJob)
	r.Post("/api/pilotage/jobs/{id}/assign", s.handleAssignPilot)
	r.Post("/api/pilotage/jobs/{id}/start", s.handleStartPilotage)
	r.Post("/api/pilotage/jobs/{id}/finish", s.handleFinishPilotage)
	r.Post("/api/pilotage/jobs/{id}/report", s.handleFinalizeReport)
	r.Get("/api/pilotage/reports/{id}/file", s.handleReportFile)

	r.Get("/api/tug/tasks", s.handleListTugTasks)
	r.Post("/api/tug/tasks", s.handleCreateTugTask)
	r.Post("/api/tug/tasks/{id}/dispatch", s.handleDispatchTug)
	r.Post("/api/tug/tasks/{id}/retry", s.handleRetryTug)
	r.Post("/api/tug/tasks/{id}/confirm", s.handleConfirmTug)
	r.Get("/api/tug/tasks/{id}/dispatches", s.handleTugDispatches)

	r.Get("/api/windows/board", s.handleWindowBoard)
	r.Get("/api/windows/{zone}/current", s.handleCurrentWindow)
	r.Post("/api/windows", s.handlePublishWindow)

	r.Post("/api/quota", s.handleConfigureQuota)
	r.Get("/api/quota/{port}", s.handleQuotaStatus)
	r.Get("/api/audit", s.handleAuditEvents)

	return r
}

func writeHTML(w http.ResponseWriter, content string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(content))
}
