package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const demoSource = "collie-mvp-e2e-v1"

type DemoScenario struct {
	ID         string            `json:"id"`
	MissionID  string            `json:"mission_id"`
	Source     string            `json:"source"`
	Status     string            `json:"status"`
	Injections []string          `json:"injections"`
	LoadedAt   string            `json:"loaded_at"`
	Report     *CompletionReport `json:"report,omitempty"`
}

// MockApprovalAdapter is restricted by DecideGate to explicit demo Missions.
type MockApprovalAdapter struct {
	store *Store
}

func (adapter MockApprovalAdapter) Approve(gateID string) (GateDecision, error) {
	return adapter.store.DecideGate(
		gateID,
		GateDecisionInput{
			Decision: "approved", Note: "显式演示模式自动批准",
			Actor: "MockApprovalAdapter", Mock: true,
		},
	)
}

func (s *Store) ListDemoScenarios() ([]DemoScenario, error) {
	rows, err := s.db.Query(
		`SELECT d.id, d.mission_id, d.source, d.status, d.injections_json,
		        d.loaded_at, COALESCE(r.report_json, '')
		 FROM demo_bootstraps d
		 LEFT JOIN completion_reports r ON r.mission_id = d.mission_id
		 ORDER BY d.loaded_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []DemoScenario{}
	for rows.Next() {
		var item DemoScenario
		var injections, reportJSON string
		if err := rows.Scan(
			&item.ID, &item.MissionID, &item.Source, &item.Status,
			&injections, &item.LoadedAt, &reportJSON,
		); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(injections), &item.Injections); err != nil {
			return nil, err
		}
		if reportJSON != "" {
			var report CompletionReport
			if err := json.Unmarshal([]byte(reportJSON), &report); err != nil {
				return nil, err
			}
			item.Report = &report
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ResetDemoScenario() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	statements := []string{
		`DELETE FROM task_change_relations WHERE change_proposal_id IN (
			SELECT id FROM change_proposals WHERE mission_id IN (
				SELECT id FROM missions WHERE data_origin = 'mock_bootstrap'))`,
		`DELETE FROM gate_decisions WHERE gate_id IN (
			SELECT id FROM milestone_gates WHERE mission_id IN (
				SELECT id FROM missions WHERE data_origin = 'mock_bootstrap'))`,
		`DELETE FROM interventions WHERE mission_id IN (
			SELECT id FROM missions WHERE data_origin = 'mock_bootstrap')`,
		`DELETE FROM runs WHERE mission_id IN (
			SELECT id FROM missions WHERE data_origin = 'mock_bootstrap')`,
		`DELETE FROM execution_bindings WHERE task_id IN (
			SELECT id FROM tasks WHERE mission_id IN (
				SELECT id FROM missions WHERE data_origin = 'mock_bootstrap'))`,
		`DELETE FROM missions WHERE data_origin = 'mock_bootstrap'`,
	}
	for _, statement := range statements {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) LoadDemoScenario() (DemoScenario, error) {
	if err := s.ResetDemoScenario(); err != nil {
		return DemoScenario{}, err
	}
	mission, err := s.CreateMissionDraft(MissionDraftInput{
		Title:     "Collie 桌面端 MVP 演示",
		Objective: "用直接 CLI 与 MultiCA 串通偏差、重规划、证据和最终验收",
		Scope:     "仅限可重置的本地演示数据",
		Constraints: []string{
			"模拟数据不得进入正式 Mission",
			"最终验收必须留下明确审批记录",
		},
		CompletionRequirements: []string{
			"直接 CLI 交付结果具有有效测试证据",
			"MultiCA 交付结果具有有效流水线证据",
		},
	})
	if err != nil {
		return DemoScenario{}, err
	}
	if _, err := s.db.Exec(
		`UPDATE missions SET data_origin = 'mock_bootstrap' WHERE id = ?`,
		mission.ID,
	); err != nil {
		return DemoScenario{}, err
	}
	proposal := PlanProposal{
		Summary: "由两个执行资源完成实现，再由控制面依据证据验收",
		Stages: []PlanStage{{
			ID: "delivery", Title: "交付与验证", Objective: "完成双执行器交付",
			Tasks: []PlanTask{
				{ID: "direct-cli", Title: "直接 CLI 实现",
					Objective: "完成桌面端控制面实现", Role: "implementation",
					DependsOn: []string{}},
				{ID: "multica", Title: "MultiCA 集成验证",
					Objective: "验证外部运行时接入", Role: "verification",
					DependsOn: []string{}},
			},
		}},
		AcceptancePlan: AcceptancePlan{
			Checks: []AcceptanceCheck{
				{RequirementID: mission.CompletionRequirements[0].ID,
					VerificationMethod: "运行桌面端目标测试",
					RequiredEvidence:   "可复现测试结果"},
				{RequirementID: mission.CompletionRequirements[1].ID,
					VerificationMethod: "检查 MultiCA 交付流水线",
					RequiredEvidence:   "成功流水线快照"},
			},
			Gates: []MilestoneGate{{
				ID: "final", Title: "最终人工验收",
				AfterStageID: "delivery", Approver: "目标负责人", Final: true,
			}},
		},
	}
	if _, err := s.SavePlanDraft(mission.ID, "codex-default", proposal); err != nil {
		return DemoScenario{}, err
	}
	if _, err := s.PublishFirstPlanVersion(mission.ID); err != nil {
		return DemoScenario{}, err
	}
	tasks, err := s.ListTasks(mission.ID)
	if err != nil || len(tasks) != 2 {
		return DemoScenario{}, fmt.Errorf("load demo tasks: %w", err)
	}
	directRun, err := s.StartRun(tasks[0], "codex-default", "mock://workspace")
	if err != nil {
		return DemoScenario{}, err
	}
	if err := s.FinishRun(
		directRun,
		TaskExecutionResult{Status: "completed", RawReport: demoReport(
			"直接 CLI 已完成桌面端实现", "completed",
		)},
		nil,
	); err != nil {
		return DemoScenario{}, err
	}
	directEvidence, err := s.AddEvidence(EvidenceInput{
		MissionID: mission.ID, TaskID: tasks[0].ID, RunID: directRun.ID,
		RequirementID: mission.CompletionRequirements[0].ID,
		SourceType:    "test_result", ExternalURI: "mock://tests/direct-cli",
		ExternalRef: demoSource, Summary: "演示目标测试通过",
		ValidationStatus: "verified",
		Snapshot:         json.RawMessage(`{"source":"collie-mvp-e2e-v1","mock":true}`),
	})
	if err != nil {
		return DemoScenario{}, err
	}
	multiRun, err := s.StartExternalRun(
		tasks[1], "multica_squad", "mock-squad", "zh-CN",
	)
	if err != nil {
		return DemoScenario{}, err
	}
	if err := s.FinishRun(
		multiRun,
		TaskExecutionResult{
			Status: "failed", Error: "演示偏差：流水线证据缺失",
		},
		errors.New("演示偏差：流水线证据缺失"),
	); err != nil {
		return DemoScenario{}, err
	}
	changeDocument := ChangeProposalDocument{
		Summary: "保留双任务身份并增加 MultiCA 复验",
		Level:   "local", ProposedPlan: proposal,
		TaskChanges: []TaskChange{
			{ExistingTaskID: tasks[0].ID, ProposedTaskID: "direct-cli",
				Action: "unchanged", Reason: "直接 CLI 实现仍有效"},
			{ExistingTaskID: tasks[1].ID, ProposedTaskID: "multica",
				Action: "unchanged", Reason: "保留任务并重新执行",
				Rework: "重新运行 MultiCA 并收集流水线证据"},
		},
		EvidenceChanges: []EvidenceChange{{
			EvidenceID: directEvidence.ID, Status: "reverify",
			Reason: "新计划发布后重新确认已有测试结果",
		}},
		RequirementImpact: "完成要求不变；已有测试证据待复验，补齐流水线证据",
		SuggestedAction:   "确认版本 2 后重新运行 MultiCA 并完成最终验收",
	}
	if _, err := s.SaveChangeProposal(
		mission.ID, "codex-default", "MultiCA 流水线证据缺失", changeDocument,
	); err != nil {
		return DemoScenario{}, err
	}
	injections := []string{
		"runtime_profile", "cli_availability", "multica_connection",
		"mission_input", "evidence", "user_input", "approval",
	}
	rawInjections, _ := json.Marshal(injections)
	id, err := newID("demo")
	if err != nil {
		return DemoScenario{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := s.db.Exec(
		`INSERT INTO demo_bootstraps
		 (id, mission_id, source, status, injections_json, loaded_at)
		 VALUES (?, ?, ?, 'awaiting_change_approval', ?, ?)`,
		id, mission.ID, demoSource, string(rawInjections), now,
	); err != nil {
		return DemoScenario{}, err
	}
	return DemoScenario{
		ID: id, MissionID: mission.ID, Source: demoSource,
		Status: "awaiting_change_approval", Injections: injections, LoadedAt: now,
	}, nil
}

func (s *Store) RunDemoScenario(missionID string) (DemoScenario, error) {
	scenario, err := s.getDemoScenario(missionID)
	if err != nil {
		return DemoScenario{}, err
	}
	changeState, err := s.GetChangeState(missionID)
	if err != nil || len(changeState.Proposals) == 0 {
		return DemoScenario{}, errors.New("demo change proposal is missing")
	}
	if changeState.Proposals[0].ApprovalStatus == "proposed" {
		if _, err := s.DecideChangeProposal(
			changeState.Proposals[0].ID, "approved", "演示目标负责人",
		); err != nil {
			return DemoScenario{}, err
		}
	}
	mission, _ := s.GetMissionDraft(missionID)
	tasks, err := s.ListTasks(missionID)
	if err != nil || len(tasks) != 2 {
		return DemoScenario{}, errors.New("demo tasks are missing")
	}
	if tasks[1].Status != "verifying" && tasks[1].Status != "passed" {
		run, err := s.StartExternalRun(
			tasks[1], "multica_squad", "mock-squad", "zh-CN",
		)
		if err != nil {
			return DemoScenario{}, err
		}
		if err := s.FinishRun(
			run,
			TaskExecutionResult{Status: "completed", RawReport: demoReport(
				"MultiCA 复验完成并补齐流水线证据", "completed",
			)},
			nil,
		); err != nil {
			return DemoScenario{}, err
		}
	}
	tasks, _ = s.ListTasks(missionID)
	for index, requirement := range mission.CompletionRequirements {
		if _, err := s.AddEvidence(EvidenceInput{
			MissionID: missionID, TaskID: tasks[index].ID,
			RequirementID: requirement.ID, SourceType: "test_result",
			ExternalURI: fmt.Sprintf("mock://verified/%d", index+1),
			ExternalRef: demoSource, Summary: "演示复验证据",
			ValidationStatus: "verified",
			Snapshot:         json.RawMessage(`{"source":"collie-mvp-e2e-v1","mock":true}`),
		}); err != nil {
			return DemoScenario{}, err
		}
	}
	if err := s.RefreshMilestoneGates(missionID); err != nil {
		return DemoScenario{}, err
	}
	acceptance, err := s.GetAcceptanceState(missionID)
	if err != nil || len(acceptance.Gates) != 1 {
		return DemoScenario{}, errors.New("demo final gate is missing")
	}
	if acceptance.Gates[0].Status == "awaiting_approval" {
		if _, err := (MockApprovalAdapter{store: s}).Approve(
			acceptance.Gates[0].ID,
		); err != nil {
			return DemoScenario{}, err
		}
	}
	report, err := s.RefreshMissionCompletion(missionID)
	if err != nil || report == nil {
		return DemoScenario{}, errors.New("demo mission did not complete")
	}
	if _, err := s.db.Exec(
		`UPDATE demo_bootstraps SET status = 'completed' WHERE mission_id = ?`,
		missionID,
	); err != nil {
		return DemoScenario{}, err
	}
	scenario.Status = "completed"
	scenario.Report = report
	return scenario, nil
}

func (s *Store) getDemoScenario(missionID string) (DemoScenario, error) {
	var item DemoScenario
	var injections string
	err := s.db.QueryRow(
		`SELECT id, mission_id, source, status, injections_json, loaded_at
		 FROM demo_bootstraps WHERE mission_id = ?`, missionID,
	).Scan(
		&item.ID, &item.MissionID, &item.Source, &item.Status,
		&injections, &item.LoadedAt,
	)
	if err != nil {
		return DemoScenario{}, errors.New("demo scenario was not found")
	}
	if err := json.Unmarshal([]byte(injections), &item.Injections); err != nil {
		return DemoScenario{}, err
	}
	return item, nil
}

func demoReport(summary string, outcome string) string {
	report := ExecutionReport{
		SchemaVersion: "1.0", Outcome: outcome, Summary: summary,
		CompletedWork: []string{summary}, RemainingWork: []string{},
		Artifacts: []ReportArtifact{}, VerificationResults: []VerificationResult{{
			Name: "演示验证", Status: "passed", Details: "仅用于可重置演示",
		}},
		Evidence: []ReportEvidence{}, Issues: []string{}, Deviations: []string{},
		UnresolvedQuestions: []string{}, NextSteps: []string{"等待控制面验收"},
		HandoffSummary: "演示执行已交接给 Collie 控制面",
	}
	raw, _ := json.Marshal(report)
	return string(raw)
}
