package console

import (
	"fmt"

	"github.com/google/uuid"

	"vesselflow/internal/audit"
	"vesselflow/internal/berth"
	"vesselflow/internal/clock"
	"vesselflow/internal/ns"
	"vesselflow/internal/pilot"
	"vesselflow/internal/quota"
	"vesselflow/internal/store"
	"vesselflow/internal/tug"
	"vesselflow/internal/vessel"
	"vesselflow/internal/window"
)

// ApplyRequest aliases the vessel application input for HTTP handlers.
type ApplyRequest = vessel.ApplyRequest

// ScheduleRequest aliases the berth scheduling input for HTTP handlers.
type ScheduleRequest = berth.ScheduleRequest

// Server bundles every component behind one console API.
type Server struct {
	store   *store.Root
	clock   clock.Clock
	ns      *ns.Registry
	vessels *vessel.Service
	berths  *berth.Service
	pilots  *pilot.Service
	tugs    *tug.Service
	windows *window.Service
	quotas  *quota.Service
	audits  *audit.Service
}

// New assembles the console server from all component services.
func New(
	root *store.Root,
	clk clock.Clock,
	registry *ns.Registry,
	vs *vessel.Service,
	bs *berth.Service,
	ps *pilot.Service,
	ts *tug.Service,
	ws *window.Service,
	qs *quota.Service,
	as *audit.Service,
) *Server {
	return &Server{
		store:   root,
		clock:   clk,
		ns:      registry,
		vessels: vs,
		berths:  bs,
		pilots:  ps,
		tugs:    ts,
		windows: ws,
		quotas:  qs,
		audits:  as,
	}
}

// ShipView is the rendered vessel row for the console.
type ShipView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	IMO       string  `json:"imo"`
	CallSign  string  `json:"call_sign"`
	PortID    string  `json:"port_id"`
	BerthCode string  `json:"berth_code"`
	DraftM    float64 `json:"draft_m"`
	DWT       int     `json:"dwt"`
	State     string  `json:"state"`
}

func toShipView(v vessel.Vessel) ShipView {
	return ShipView{
		ID:        v.ID,
		Name:      v.Name,
		IMO:       v.IMO,
		CallSign:  v.CallSign,
		PortID:    v.PortID,
		BerthCode: v.BerthCode,
		DraftM:    v.DraftM,
		DWT:       v.DWT,
		State:     string(v.State),
	}
}

// ListVessels renders the live vessel list through the current state reader.
func (s *Server) ListVessels(portID string) ([]ShipView, error) {
	vs, err := s.vessels.List(portID)
	if err != nil {
		return nil, err
	}
	views := make([]ShipView, 0, len(vs))
	for _, v := range vs {
		cur, err := s.vessels.Current(v.ID)
		if err != nil {
			return nil, err
		}
		views = append(views, toShipView(cur))
	}
	return views, nil
}

// FleetOverview serves the cached snapshot used by the overview board.
func (s *Server) FleetOverview() []ShipView {
	snapshot := s.vessels.SnapshotList()
	views := make([]ShipView, 0, len(snapshot))
	for _, v := range snapshot {
		views = append(views, toShipView(v))
	}
	return views
}

// RegisterRequest is the input for vessel registration.
type RegisterRequest struct {
	Name      string  `json:"name"`
	IMO       string  `json:"imo"`
	CallSign  string  `json:"call_sign"`
	PortID    string  `json:"port_id"`
	BerthCode string  `json:"berth_code"`
	DraftM    float64 `json:"draft_m"`
	DWT       int     `json:"dwt"`
}

// RegisterVessel adds a new vessel through the vessel service.
func (s *Server) RegisterVessel(req RegisterRequest) (vessel.Vessel, error) {
	return s.vessels.Register(req.Name, req.IMO, req.CallSign, req.PortID, req.BerthCode, req.DraftM, req.DWT)
}

// ChangeState moves a vessel through its lifecycle and refreshes the snapshot.
func (s *Server) ChangeState(id string, state string) error {
	v, err := s.vessels.Current(id)
	if err != nil {
		return err
	}
	switch state {
	case string(vessel.StateInPort):
		if err := s.vessels.SetState(id, vessel.StateInPort, nil); err != nil {
			return err
		}
		if err := s.quotas.Add(v.PortID, 1); err != nil {
			return err
		}
		if err := s.audits.RecordSuccess(audit.Event{
			ID:       uuid.NewString(),
			Type:     "vessel_berthed",
			EntityID: v.ID,
			PortID:   v.PortID,
			Message:  fmt.Sprintf("vessel %s berthed at %s", v.Name, v.BerthCode),
			At:       s.clock.Now(),
		}); err != nil {
			return err
		}
	case string(vessel.StateDeparted):
		rec := berth.BerthingRecord{
			ID:        uuid.NewString(),
			PortID:    v.PortID,
			BerthCode: v.BerthCode,
			VesselID:  v.ID,
			DWT:       v.DWT,
			InAt:      v.UpdatedAt,
			OutAt:     s.clock.Now(),
			CreatedAt: s.clock.Now(),
		}
		if err := s.vessels.SetState(id, vessel.StateDeparted, func() error {
			return s.berths.AppendRecord(rec)
		}); err != nil {
			return err
		}
		plans, err := s.Plans("")
		if err != nil {
			return err
		}
		for _, plan := range plans {
			if plan.VesselID == v.ID && plan.Status == berth.PlanConfirmed {
				if err := s.berths.MarkPlanStatus(plan.ID, berth.PlanExecuted); err != nil {
					return err
				}
			}
		}
		if err := s.quotas.Add(v.PortID, -1); err != nil {
			return err
		}
		if err := s.audits.RecordSuccess(audit.Event{
			ID:       uuid.NewString(),
			Type:     "vessel_departed",
			EntityID: v.ID,
			PortID:   v.PortID,
			Message:  fmt.Sprintf("vessel %s departed", v.Name),
			At:       s.clock.Now(),
		}); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported state %q", state)
	}
	return s.vessels.Refresh()
}

// ApplyApplication accepts a berthing application.
func (s *Server) ApplyApplication(req vessel.ApplyRequest) (vessel.Application, error) {
	return s.vessels.Apply(req)
}

// SchedulePlan creates a berth plan through the scheduler.
func (s *Server) SchedulePlan(req berth.ScheduleRequest) (berth.BerthPlan, error) {
	return s.berths.Schedule(req)
}

// Plans lists plan segments.
func (s *Server) Plans(berthCode string) ([]berth.BerthPlan, error) {
	return s.berths.Plans(berthCode)
}

// Records lists berthing records.
func (s *Server) Records(berthCode string) ([]berth.BerthingRecord, error) {
	return s.berths.Records(berthCode)
}

// ConfirmPlan acknowledges a plan segment.
func (s *Server) ConfirmPlan(planID string) error {
	return s.berths.ConfirmSegment(planID)
}

// OpenStatsWindow opens a statistics window.
func (s *Server) OpenStatsWindow(portID, period string) (berth.StatsWindow, error) {
	return s.berths.NewStatsWindow(portID, period)
}

// CloseStatsWindow closes a statistics window.
func (s *Server) CloseStatsWindow(id string) (berth.Summary, error) {
	return s.berths.CloseWindow(id)
}

// Pilots lists the roster.
func (s *Server) Pilots() ([]pilot.Pilot, error) {
	return s.pilots.Pilots()
}

// RegisterPilot adds a pilot.
func (s *Server) RegisterPilot(name, licenseNo, rank string) (pilot.Pilot, error) {
	return s.pilots.RegisterPilot(name, licenseNo, rank)
}

// CreatePilotageJob opens a job.
func (s *Server) CreatePilotageJob(vesselID, vesselName, berthCode string) (pilot.PilotageJob, error) {
	return s.pilots.CreateJob(vesselID, vesselName, berthCode)
}

// AssignPilot binds a pilot.
func (s *Server) AssignPilot(jobID, pilotID string) error {
	return s.pilots.AssignPilot(jobID, pilotID)
}

// StartPilotage marks boarding.
func (s *Server) StartPilotage(jobID string) error {
	return s.pilots.StartJob(jobID)
}

// FinishPilotage marks off-board.
func (s *Server) FinishPilotage(jobID string) error {
	return s.pilots.FinishJob(jobID)
}

// FinalizePilotageReport writes the report file and marks it done.
func (s *Server) FinalizePilotageReport(jobID string, content []byte) (pilot.Report, error) {
	return s.pilots.Finalize(jobID, content)
}

// PilotageJobs lists jobs.
func (s *Server) PilotageJobs() ([]pilot.PilotageJob, error) {
	return s.pilots.Jobs()
}

// CompletedReports lists done reports.
func (s *Server) CompletedReports() ([]pilot.Report, error) {
	return s.pilots.Completed()
}

// ReportFileContent returns the raw report file bytes.
func (s *Server) ReportFileContent(reportID string) ([]byte, error) {
	return s.pilots.ReadReportFile(reportID)
}

// TugTasks lists tug tasks.
func (s *Server) TugTasks() ([]tug.TugTask, error) {
	return s.tugs.Tasks()
}

// CreateTugTask opens a tug task.
func (s *Server) CreateTugTask(vesselID, berthCode, kind string) (tug.TugTask, error) {
	return s.tugs.CreateTask(vesselID, berthCode, kind)
}

// DispatchTug delivers a task.
func (s *Server) DispatchTug(taskID string) (tug.DispatchRecord, error) {
	return s.tugs.Dispatch(taskID)
}

// RetryTug re-delivers an unconfirmed task.
func (s *Server) RetryTug(taskID string) (tug.DispatchRecord, error) {
	return s.tugs.Retry(taskID)
}

// ConfirmTug records confirmation.
func (s *Server) ConfirmTug(taskID, by string) (tug.Confirmation, error) {
	return s.tugs.Confirm(taskID, by)
}

// PublishWindow publishes a new weather restriction and refreshes the board.
func (s *Server) PublishWindow(zoneID string, windLimit, visibilityLimit int, draftLimitM float64) (window.Window, error) {
	w, err := s.windows.Publish(zoneID, windLimit, visibilityLimit, draftLimitM)
	if err != nil {
		return window.Window{}, err
	}
	if err := s.windows.Refresh(); err != nil {
		return window.Window{}, err
	}
	return w, nil
}

// CurrentWindow reads the live window for a zone.
func (s *Server) CurrentWindow(zoneID string) (window.Window, error) {
	return s.windows.Current(zoneID)
}

// WindowBoard returns the cached window board.
func (s *Server) WindowBoard() []window.Window {
	return s.windows.Board()
}

// ConfigureQuota sets the in-port capacity.
func (s *Server) ConfigureQuota(portID string, limit int) error {
	if limit <= 0 {
		port, err := s.ns.Port(portID)
		if err != nil {
			return err
		}
		limit = port.Capacity
	}
	return s.quotas.Configure(portID, limit)
}

// AckFor returns the acknowledgment of a plan segment.
func (s *Server) AckFor(planID string) (berth.Ack, error) {
	return s.berths.LoadAck(planID)
}

// TugDispatches lists the delivery history of a tug task.
func (s *Server) TugDispatches(taskID string) ([]tug.DispatchRecord, error) {
	return s.tugs.Dispatches(taskID)
}

// QuotaStatus returns usage and limit for a port.
func (s *Server) QuotaStatus(portID string) (int, int, error) {
	usage, err := s.quotas.Current(portID)
	if err != nil {
		return 0, 0, err
	}
	limit, err := s.quotas.Limit(portID)
	if err != nil {
		return 0, 0, err
	}
	return usage, limit, nil
}

// AuditEvents lists audit events.
func (s *Server) AuditEvents(portID string, limit int) ([]audit.Event, error) {
	return s.audits.List(portID, limit)
}

// Ports lists registered ports.
func (s *Server) Ports() ([]ns.Port, error) {
	return s.ns.Ports()
}

// Berths lists berths of a port.
func (s *Server) Berths(portID string) ([]ns.Berth, error) {
	if portID == "" {
		ports, err := s.ns.Ports()
		if err != nil {
			return nil, err
		}
		if len(ports) == 0 {
			return []ns.Berth{}, nil
		}
		portID = ports[0].ID
	}
	return s.ns.Berths(portID)
}
