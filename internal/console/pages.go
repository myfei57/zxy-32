package console

import (
	"strings"

	"vesselflow/internal/ns"
)

// layout wraps a page body in the shared console shell.
func layout(title, active, body string) string {
	return `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<title>` + esc(title) + ` - VesselFlow</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;background:#f4f6f8;color:#1f2933}
nav{background:#0b3d5c;color:#fff;padding:10px 24px}
nav a{color:#cfe8f5;margin-right:18px;text-decoration:none}
nav a.active{color:#fff;font-weight:700}
main{padding:24px}
h1{font-size:22px}
table{border-collapse:collapse;width:100%;background:#fff;margin-top:12px}
th,td{border:1px solid #d6dde3;padding:8px;text-align:left;font-size:14px}
th{background:#eef3f7}
.badge{display:inline-block;padding:2px 8px;border-radius:10px;background:#e2e8ee;font-size:12px}
.ok{background:#d8f3dc;color:#14651f}
.warn{background:#fdeeca;color:#7a4d00}
</style>
</head>
<body>
<nav>` + navLinks(active) + `</nav>
<main>` + body + `</main>
</body>
</html>`
}

func navLinks(active string) string {
	var b strings.Builder
	items := []struct {
		href, label, key string
	}{
		{"/", "总览", "index"},
		{"/ships", "船舶", "ships"},
		{"/berths", "泊位", "berths"},
		{"/pilotage", "引航", "pilotage"},
		{"/audit", "审计", "audit"},
	}
	for _, item := range items {
		cls := ""
		if item.key == active {
			cls = ` class="active"`
		}
		b.WriteString(`<a href="` + item.href + `"` + cls + `>` + item.label + `</a>`)
	}
	return b.String()
}

func table(headers []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString("<table><thead><tr>")
	for _, h := range headers {
		b.WriteString("<th>" + esc(h) + "</th>")
	}
	b.WriteString("</tr></thead><tbody>")
	for _, row := range rows {
		b.WriteString("<tr>")
		for _, cell := range row {
			b.WriteString("<td>" + cell + "</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>")
	return b.String()
}

// IndexPage renders the console landing page.
func (s *Server) IndexPage() string {
	views := s.FleetOverview()
	ports, _ := s.Ports()
	body := `<h1>港口调度总览</h1>
<p>VesselFlow 港口船舶进出港与引航调度平台，当前在途/在港/离港船舶合计 ` + itoa(len(views)) + ` 艘，注册港区 ` + itoa(len(ports)) + ` 个。</p>`
	return layout("总览", "index", body)
}

// ShipsPage renders the vessel console page.
func (s *Server) ShipsPage(portID string) string {
	views, err := s.ListVessels(portID)
	if err != nil {
		return layout("船舶", "ships", `<h1>船舶</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	rows := make([][]string, 0, len(views))
	for _, v := range views {
		stateClass := "badge"
		if v.State == "in_port" {
			stateClass = "badge ok"
		}
		rows = append(rows, []string{
			esc(v.Name),
			esc(v.IMO),
			esc(v.CallSign),
			esc(v.BerthCode),
			esc(ftoa(v.DraftM)),
			esc(itoa(v.DWT)),
			`<span class="` + stateClass + `">` + esc(v.State) + `</span>`,
		})
	}
	body := `<h1>船舶</h1>` + table(
		[]string{"船名", "IMO", "呼号", "泊位", "吃水", "载重吨", "状态"},
		rows,
	)
	return layout("船舶", "ships", body)
}

// BerthsPage renders the berth plan and record console page.
func (s *Server) BerthsPage(berthCode string) string {
	berths, err := s.Berths("")
	if err != nil {
		return layout("泊位", "berths", `<h1>泊位</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	plans, err := s.Plans(berthCode)
	if err != nil {
		return layout("泊位", "berths", `<h1>泊位</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	records, err := s.Records(berthCode)
	if err != nil {
		return layout("泊位", "berths", `<h1>泊位</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	planRows := make([][]string, 0, len(plans))
	for _, p := range plans {
		planRows = append(planRows, []string{
			esc(itoa(p.Seq)),
			esc(p.BerthCode),
			esc(p.VesselID),
			esc(p.Start.Format("01-02 15:04")),
			esc(p.End.Format("01-02 15:04")),
			esc(string(p.Status)),
		})
	}
	recRows := make([][]string, 0, len(records))
	for _, rec := range records {
		recRows = append(recRows, []string{
			esc(rec.BerthCode),
			esc(rec.VesselID),
			esc(rec.InAt.Format("01-02 15:04")),
			esc(rec.OutAt.Format("01-02 15:04")),
			esc(itoa(rec.DWT)),
		})
	}
	body := `<h1>泊位计划与靠离泊记录</h1>
<h2>泊位</h2>` + table(
		[]string{"泊位代码", "名称", "长度", "吃水限制"},
		berthRows(berths),
	) + `<h2>计划</h2>` + table(
		[]string{"序号", "泊位", "船舶", "开始", "结束", "状态"},
		planRows,
	) + `<h2>记录</h2>` + table(
		[]string{"泊位", "船舶", "靠泊", "离泊", "载重吨"},
		recRows,
	)
	return layout("泊位", "berths", body)
}

func berthRows(berths []ns.Berth) [][]string {
	rows := make([][]string, 0, len(berths))
	for _, b := range berths {
		rows = append(rows, []string{
			esc(b.Code),
			esc(b.Name),
			esc(itoa(b.LengthM)),
			esc(ftoa(b.DraftLimitM)),
		})
	}
	return rows
}

// PilotagePage renders the pilotage console page.
func (s *Server) PilotagePage() string {
	jobs, err := s.PilotageJobs()
	if err != nil {
		return layout("引航", "pilotage", `<h1>引航</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	reports, err := s.CompletedReports()
	if err != nil {
		return layout("引航", "pilotage", `<h1>引航</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	jobRows := make([][]string, 0, len(jobs))
	for _, j := range jobs {
		jobRows = append(jobRows, []string{
			esc(j.VesselName),
			esc(j.BerthCode),
			esc(j.PilotID),
			esc(j.Status),
		})
	}
	reportRows := make([][]string, 0, len(reports))
	for _, rp := range reports {
		done := `<span class="badge ok">已出</span>`
		if !rp.Done {
			done = `<span class="badge warn">未出</span>`
		}
		reportRows = append(reportRows, []string{
			esc(rp.VesselName),
			esc(rp.BerthCode),
			done,
		})
	}
	body := `<h1>引航作业与报告</h1>
<h2>作业</h2>` + table(
		[]string{"船名", "泊位", "引航员", "状态"},
		jobRows,
	) + `<h2>报告</h2>` + table(
		[]string{"船名", "泊位", "状态"},
		reportRows,
	)
	return layout("引航", "pilotage", body)
}

// AuditPage renders the audit console page.
func (s *Server) AuditPage(portID string, limit int) string {
	events, err := s.AuditEvents(portID, limit)
	if err != nil {
		return layout("审计", "audit", `<h1>审计</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	rows := make([][]string, 0, len(events))
	for _, ev := range events {
		mark := `<span class="badge warn">失败</span>`
		if ev.Success {
			mark = `<span class="badge ok">成功</span>`
		}
		rows = append(rows, []string{
			esc(ev.At.Format("01-02 15:04:05")),
			esc(ev.Type),
			esc(ev.EntityID),
			esc(ev.Message),
			mark,
		})
	}
	body := `<h1>审计流水</h1>` + table(
		[]string{"时间", "类型", "对象", "内容", "结果"},
		rows,
	)
	return layout("审计", "audit", body)
}
