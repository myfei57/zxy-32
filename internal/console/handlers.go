package console

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"vesselflow/internal/quota"
	"vesselflow/internal/tug"
	"vesselflow/internal/window"
)

// decodeJSON parses the request body into v.
func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func queryInt(r *http.Request, name string, fallback int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func queryString(r *http.Request, name string) string {
	return r.URL.Query().Get(name)
}

func (s *Server) handleRegisterVessel(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	v, err := s.RegisterVessel(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleListVessels(w http.ResponseWriter, r *http.Request) {
	views, err := s.ListVessels(queryString(r, "port"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, views)
}

func (s *Server) handleFleetOverview(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.FleetOverview())
}

func (s *Server) handleChangeState(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	var body struct {
		State string `json:"state"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.ChangeState(id, body.State); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleApplyApplication(w http.ResponseWriter, r *http.Request) {
	var req ApplyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	app, err := s.ApplyApplication(req)
	if err != nil {
		status := http.StatusBadRequest
		var qe quota.ErrQuotaExceeded
		if errors.As(err, &qe) {
			status = http.StatusConflict
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusCreated, app)
}

func (s *Server) handleSchedulePlan(w http.ResponseWriter, r *http.Request) {
	var req ScheduleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	plan, err := s.SchedulePlan(req)
	if err != nil {
		status := http.StatusBadRequest
		var re window.ErrRestricted
		if errors.As(err, &re) {
			status = http.StatusConflict
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusCreated, plan)
}

func (s *Server) handleListPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := s.Plans(queryString(r, "berth"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (s *Server) handleListRecords(w http.ResponseWriter, r *http.Request) {
	records, err := s.Records(queryString(r, "berth"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handleConfirmPlan(w http.ResponseWriter, r *http.Request) {
	if err := s.ConfirmPlan(pathParam(r, "id")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "confirmed"})
}

func (s *Server) handlePlanAck(w http.ResponseWriter, r *http.Request) {
	ack, err := s.AckFor(pathParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, ack)
}

func (s *Server) handleOpenStatsWindow(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PortID string `json:"port_id"`
		Period string `json:"period"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	win, err := s.OpenStatsWindow(body.PortID, body.Period)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, win)
}

func (s *Server) handleCloseStatsWindow(w http.ResponseWriter, r *http.Request) {
	summary, err := s.CloseStatsWindow(pathParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleListPilots(w http.ResponseWriter, r *http.Request) {
	pilots, err := s.Pilots()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, pilots)
}

func (s *Server) handleRegisterPilot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name      string `json:"name"`
		LicenseNo string `json:"license_no"`
		Rank      string `json:"rank"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	p, err := s.RegisterPilot(body.Name, body.LicenseNo, body.Rank)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleCreatePilotageJob(w http.ResponseWriter, r *http.Request) {
	var body struct {
		VesselID   string `json:"vessel_id"`
		VesselName string `json:"vessel_name"`
		BerthCode  string `json:"berth_code"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job, err := s.CreatePilotageJob(body.VesselID, body.VesselName, body.BerthCode)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, job)
}

func (s *Server) handleAssignPilot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PilotID string `json:"pilot_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.AssignPilot(pathParam(r, "id"), body.PilotID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "assigned"})
}

func (s *Server) handleStartPilotage(w http.ResponseWriter, r *http.Request) {
	if err := s.StartPilotage(pathParam(r, "id")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "boarding"})
}

func (s *Server) handleFinishPilotage(w http.ResponseWriter, r *http.Request) {
	if err := s.FinishPilotage(pathParam(r, "id")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "finished"})
}

func (s *Server) handleFinalizeReport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	report, err := s.FinalizePilotageReport(pathParam(r, "id"), []byte(body.Content))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, report)
}

func (s *Server) handleReportFile(w http.ResponseWriter, r *http.Request) {
	content, err := s.ReportFileContent(pathParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func (s *Server) handleListPilotageJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := s.PilotageJobs()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, jobs)
}

func (s *Server) handleListTugTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.TugTasks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (s *Server) handleCreateTugTask(w http.ResponseWriter, r *http.Request) {
	var body struct {
		VesselID  string `json:"vessel_id"`
		BerthCode string `json:"berth_code"`
		Kind      string `json:"kind"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	task, err := s.CreateTugTask(body.VesselID, body.BerthCode, body.Kind)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (s *Server) handleDispatchTug(w http.ResponseWriter, r *http.Request) {
	rec, err := s.DispatchTug(pathParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleRetryTug(w http.ResponseWriter, r *http.Request) {
	rec, err := s.RetryTug(pathParam(r, "id"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, tug.ErrAlreadyConfirmed) {
			status = http.StatusConflict
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleConfirmTug(w http.ResponseWriter, r *http.Request) {
	var body struct {
		By string `json:"by"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	conf, err := s.ConfirmTug(pathParam(r, "id"), body.By)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, conf)
}

func (s *Server) handleTugDispatches(w http.ResponseWriter, r *http.Request) {
	records, err := s.TugDispatches(pathParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handlePublishWindow(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ZoneID          string  `json:"zone_id"`
		WindLimit       int     `json:"wind_limit"`
		VisibilityLimit int     `json:"visibility_limit"`
		DraftLimitM     float64 `json:"draft_limit_m"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	wnd, err := s.PublishWindow(body.ZoneID, body.WindLimit, body.VisibilityLimit, body.DraftLimitM)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, wnd)
}

func (s *Server) handleCurrentWindow(w http.ResponseWriter, r *http.Request) {
	wnd, err := s.CurrentWindow(pathParam(r, "zone"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, wnd)
}

func (s *Server) handleWindowBoard(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.WindowBoard())
}

func (s *Server) handleConfigureQuota(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PortID string `json:"port_id"`
		Limit  int    `json:"limit"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.ConfigureQuota(body.PortID, body.Limit); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "configured"})
}

func (s *Server) handleQuotaStatus(w http.ResponseWriter, r *http.Request) {
	usage, limit, err := s.QuotaStatus(pathParam(r, "port"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"usage": usage, "limit": limit})
}

func (s *Server) handleAuditEvents(w http.ResponseWriter, r *http.Request) {
	events, err := s.AuditEvents(queryString(r, "port"), queryInt(r, "limit", 100))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *Server) handlePorts(w http.ResponseWriter, r *http.Request) {
	ports, err := s.Ports()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, ports)
}
