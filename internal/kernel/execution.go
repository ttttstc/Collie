package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// TaskRecord is Collie's current authoritative state for one published Task.
type TaskRecord struct {
	ID          string   `json:"id"`
	MissionID   string   `json:"mission_id"`
	PlanID      string   `json:"plan_id"`
	PlanVersion int      `json:"plan_version"`
	LogicalID   string   `json:"logical_id"`
	StageID     string   `json:"stage_id"`
	Title       string   `json:"title"`
	Objective   string   `json:"objective"`
	Role        string   `json:"role"`
	DependsOn   []string `json:"depends_on"`
	Status      string   `json:"status"`
	Revision    int      `json:"revision"`
}

// PromptContext is the bounded authoritative context for one Task handoff.
type PromptContext struct {
	Mission  MissionDraft
	Plan     PlanVersion
	Task     TaskRecord
	Workpad  ExecutionWorkpad
	Language string
}

// PackageTaskPrompt creates the role and Task handoff contract for an executor.
func PackageTaskPrompt(context PromptContext) (string, error) {
	roleInstruction, ok := roleInstructions[context.Task.Role]
	if !ok {
		return "", fmt.Errorf("unsupported task role %q", context.Task.Role)
	}
	if context.Task.ID == "" || context.Task.Objective == "" {
		return "", errors.New("task identity and objective are required")
	}
	var constraints strings.Builder
	for _, constraint := range context.Mission.Constraints {
		fmt.Fprintf(&constraints, "- %s\n", constraint)
	}
	var requirements strings.Builder
	for _, requirement := range context.Mission.CompletionRequirements {
		fmt.Fprintf(&requirements, "- %s: %s\n", requirement.ID, requirement.Description)
	}
	var verification strings.Builder
	for _, check := range context.Plan.Proposal.AcceptancePlan.Checks {
		fmt.Fprintf(
			&verification,
			"- %s：%s；所需证据：%s\n",
			check.RequirementID,
			check.VerificationMethod,
			check.RequiredEvidence,
		)
	}
	language := "简体中文"
	if context.Language == "en" {
		language = "English"
	}
	workpadJSON, err := json.Marshal(struct {
		Steps                []string `json:"steps"`
		VerificationProgress []string `json:"verification_progress"`
		Notes                []string `json:"notes"`
		Confusions           []string `json:"confusions"`
		HandoffSummary       string   `json:"handoff_summary"`
	}{
		Steps:                context.Workpad.Steps,
		VerificationProgress: context.Workpad.VerificationProgress,
		Notes:                context.Workpad.Notes,
		Confusions:           context.Workpad.Confusions,
		HandoffSummary:       context.Workpad.HandoffSummary,
	})
	if err != nil {
		return "", fmt.Errorf("encode execution workpad: %w", err)
	}
	return fmt.Sprintf(`你正在执行 Collie 计划版本 %d 中的一个独立 Task。

角色：%s
角色纪律：%s
输出语言：%s

Mission：%s
Mission 目标结果：%s
Mission 范围：%s

当前 Task：%s
Task ID：%s
Task 修订号：%d
Task 目标：%s

约束：
%s
完成要求：
%s
既定验证：
%s
执行工作台（仅供执行交接，不得修改正式计划或验收方案）：
%s
只处理当前 Task。不要擅自修改 Mission、计划、依赖或验收方案。
结束前必须返回一个 JSON 对象，不要在 JSON 外添加文字。Schema：
{
  "schema_version": "1.0",
  "outcome": "completed|partial|blocked",
  "summary": "结果摘要",
  "completed_work": ["已完成工作"],
  "remaining_work": ["剩余工作"],
  "artifacts": [{"name":"产物名","uri":"文件或外部引用"}],
  "verification_results": [{"name":"验证项","status":"passed|failed|not_run","details":"结果"}],
  "evidence": [{"kind":"test|artifact|commit|other","uri":"引用","summary":"说明"}],
  "issues": ["发现的问题"],
  "deviations": ["相对当前计划的偏差"],
  "unresolved_questions": ["未解决问题"],
  "next_steps": ["建议下一步"],
  "handoff_summary": "供后续 Run 或执行者使用的交接摘要"
}`,
		context.Plan.Version,
		context.Task.Role,
		roleInstruction,
		language,
		context.Mission.Title,
		context.Mission.Objective,
		context.Mission.Scope,
		context.Task.Title,
		context.Task.ID,
		context.Task.Revision,
		context.Task.Objective,
		constraints.String(),
		requirements.String(),
		verification.String(),
		string(workpadJSON),
	), nil
}

var roleInstructions = map[string]string{
	"research":       "调查事实与来源，区分证据、推断和未知项，不实施未经授权的变更。",
	"design":         "从目标与约束推导最小完整方案，明确取舍、接口和验证方式。",
	"implementation": "只修改完成当前 Task 必需的内容，运行相关验证并如实报告剩余问题。",
	"verification":   "独立验证既定要求，记录可复现证据，不把执行者自述视为通过。",
	"review":         "审查正确性、风险与验收缺口，不顺手扩展实现范围。",
}

// ListTasks returns the current Task projection for one Mission.
func (s *Store) ListTasks(missionID string) ([]TaskRecord, error) {
	rows, err := s.db.Query(
		`SELECT id, mission_id, plan_id, plan_version, logical_id, stage_id, title, objective,
		        role, depends_on_json, status, revision
		 FROM tasks
		 WHERE mission_id = ? AND current = 1
		 ORDER BY stage_position, task_position`,
		missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()
	tasks := []TaskRecord{}
	for rows.Next() {
		var task TaskRecord
		var dependenciesJSON string
		if err := rows.Scan(
			&task.ID,
			&task.MissionID,
			&task.PlanID,
			&task.PlanVersion,
			&task.LogicalID,
			&task.StageID,
			&task.Title,
			&task.Objective,
			&task.Role,
			&dependenciesJSON,
			&task.Status,
			&task.Revision,
		); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		if err := json.Unmarshal([]byte(dependenciesJSON), &task.DependsOn); err != nil {
			return nil, fmt.Errorf("decode task dependencies: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}
	return tasks, nil
}

func materializeTasks(transaction *sql.Tx, version PlanVersion) error {
	for stagePosition, stage := range version.Proposal.Stages {
		for taskPosition, plannedTask := range stage.Tasks {
			dependencies := make([]string, len(plannedTask.DependsOn))
			for index, dependency := range plannedTask.DependsOn {
				dependencies[index] = materializedTaskID(version.ID, dependency)
			}
			dependenciesJSON, err := json.Marshal(dependencies)
			if err != nil {
				return fmt.Errorf("encode task dependencies: %w", err)
			}
			status := "ready"
			if len(plannedTask.DependsOn) > 0 {
				status = "waiting_dependency"
			}
			if _, err := transaction.Exec(
				`INSERT INTO tasks
				 (id, mission_id, plan_id, plan_version, logical_id, stage_id, stage_position,
				  task_position, title, objective, role, depends_on_json, status, revision)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`,
				materializedTaskID(version.ID, plannedTask.ID),
				version.MissionID,
				version.ID,
				version.Version,
				plannedTask.ID,
				stage.ID,
				stagePosition,
				taskPosition,
				plannedTask.Title,
				plannedTask.Objective,
				plannedTask.Role,
				string(dependenciesJSON),
				status,
			); err != nil {
				return fmt.Errorf("materialize task %q: %w", plannedTask.ID, err)
			}
			if _, err := transaction.Exec(
				`INSERT INTO execution_workpads
				 (task_id, steps_json, verification_progress_json, notes_json,
				  confusions_json, handoff_summary, source_run_id,
				  source_binding_id, revision, updated_at)
				 VALUES (?, '[]', '[]', '[]', '[]', '', '', '', 1, ?)`,
				materializedTaskID(version.ID, plannedTask.ID),
				version.PublishedAt,
			); err != nil {
				return fmt.Errorf("materialize workpad %q: %w", plannedTask.ID, err)
			}
		}
	}
	return nil
}

func materializedTaskID(planID string, taskID string) string {
	return planID + "__" + taskID
}
