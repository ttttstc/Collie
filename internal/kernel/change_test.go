package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestChangeProposalHasNoEffectUntilApprovalThenPublishesVersion(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "计划变更")
	evidence, err := store.AddEvidence(EvidenceInput{
		MissionID: mission.ID, TaskID: task.ID,
		RequirementID: mission.CompletionRequirements[0].ID,
		SourceType:    "test_result", ExternalURI: "test://v1",
		Summary: "版本一测试通过", ValidationStatus: "verified",
	})
	if err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	proposedPlan := oneTaskProposal(mission.CompletionRequirements[0].ID)
	proposedPlan.Summary = "保留实现并增加复验"
	proposedPlan.Stages[0].Tasks = append(proposedPlan.Stages[0].Tasks, PlanTask{
		ID: "task-reverify", Title: "复验已有结果",
		Objective: "确认版本二仍满足要求", Role: "verification",
		DependsOn: []string{"task-1"},
	})
	document := ChangeProposalDocument{
		Summary: "增加独立复验", Level: "local", ProposedPlan: proposedPlan,
		TaskChanges: []TaskChange{
			{ExistingTaskID: task.ID, ProposedTaskID: "task-1",
				Action: "unchanged", Reason: "实现范围未变化"},
			{ProposedTaskID: "task-reverify", Action: "add",
				Reason: "偏差需要复验", Rework: "运行回归测试"},
		},
		EvidenceChanges: []EvidenceChange{{
			EvidenceID: evidence.ID, Status: "reverify", Reason: "计划增加复验步骤",
		}},
		RequirementImpact: "完成要求不变，证据需要复验",
		SuggestedAction:   "确认后执行新增复验 Task",
	}
	proposal, err := store.SaveChangeProposal(
		mission.ID, "codex-default", "发现兼容性偏差", document,
	)
	if err != nil {
		t.Fatalf("save change proposal: %v", err)
	}
	before, _ := store.GetPlanState(mission.ID)
	beforeTasks, _ := store.ListTasks(mission.ID)
	if before.CurrentVersion.Version != 1 || len(beforeTasks) != 1 ||
		beforeTasks[0].ID != task.ID {
		t.Fatalf("proposal changed current plan: plan=%#v tasks=%#v", before, beforeTasks)
	}

	version, err := store.DecideChangeProposal(proposal.ID, "approved", "目标负责人")
	if err != nil {
		t.Fatalf("approve change proposal: %v", err)
	}
	afterTasks, _ := store.ListTasks(mission.ID)
	acceptance, _ := store.GetAcceptanceState(mission.ID)
	changeState, _ := store.GetChangeState(mission.ID)
	if version.Version != 2 || len(afterTasks) != 2 ||
		afterTasks[0].ID != task.ID || afterTasks[0].Revision != 2 {
		t.Fatalf("published change = %#v tasks=%#v", version, afterTasks)
	}
	if acceptance.Requirements[0].Satisfied ||
		acceptance.Requirements[0].Evidence[0].ReassessmentStatus != "reverify" {
		t.Fatalf("evidence was not reassessed: %#v", acceptance)
	}
	if changeState.Proposals[0].ApprovalStatus != "approved" ||
		changeState.Proposals[0].ApprovedBy != "目标负责人" {
		t.Fatalf("change audit = %#v", changeState)
	}

	thirdProposal, err := store.SaveChangeProposal(
		mission.ID, "codex-default", "复验完成",
		ChangeProposalDocument{
			Summary: "保留版本二任务", Level: "local", ProposedPlan: proposedPlan,
			TaskChanges: []TaskChange{
				{ExistingTaskID: afterTasks[0].ID, ProposedTaskID: "task-1",
					Action: "unchanged", Reason: "实现继续有效"},
				{ExistingTaskID: afterTasks[1].ID, ProposedTaskID: "task-reverify",
					Action: "unchanged", Reason: "复验任务继续有效"},
			},
			EvidenceChanges: []EvidenceChange{{
				EvidenceID: evidence.ID, Status: "valid", Reason: "复验完成",
			}},
			RequirementImpact: "完成要求不变", SuggestedAction: "确认复验结果",
		},
	)
	if err != nil {
		t.Fatalf("save third-version proposal: %v", err)
	}
	if _, err := store.DecideChangeProposal(
		thirdProposal.ID, "approved", "目标负责人",
	); err != nil {
		t.Fatalf("approve third version: %v", err)
	}
	thirdTasks, _ := store.ListTasks(mission.ID)
	if thirdTasks[0].ID != task.ID || thirdTasks[0].PlanVersion != 3 {
		t.Fatalf("stable Task identity after second change = %#v", thirdTasks)
	}
}

func TestChangeProposalRecordsReplacementRelationship(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "替代任务")
	proposedPlan := oneTaskProposal(mission.CompletionRequirements[0].ID)
	proposedPlan.Stages[0].Tasks[0] = PlanTask{
		ID: "task-replacement", Title: "替代实现",
		Objective: "按修正方案重新实现", Role: "implementation", DependsOn: []string{},
	}
	proposal, err := store.SaveChangeProposal(
		mission.ID, "codex-default", "原实现路径失效",
		ChangeProposalDocument{
			Summary: "替代原任务", Level: "major", ProposedPlan: proposedPlan,
			TaskChanges: []TaskChange{{
				ExistingTaskID: task.ID, ProposedTaskID: "task-replacement",
				Action: "replace", Reason: "需要新的实现路径", Rework: "重新实现",
			}},
			EvidenceChanges:   []EvidenceChange{},
			RequirementImpact: "要求不变", SuggestedAction: "确认替代",
		},
	)
	if err != nil {
		t.Fatalf("save replacement proposal: %v", err)
	}
	if _, err := store.DecideChangeProposal(
		proposal.ID, "approved", "目标负责人",
	); err != nil {
		t.Fatalf("approve replacement: %v", err)
	}
	tasks, _ := store.ListTasks(mission.ID)
	state, _ := store.GetChangeState(mission.ID)
	oldTask, err := store.GetTask(task.ID)
	if err != nil {
		t.Fatalf("get historical task: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID == task.ID ||
		oldTask.Status != "superseded" ||
		len(state.Relations) != 1 ||
		state.Relations[0].OldTaskID != task.ID ||
		state.Relations[0].NewTaskID != tasks[0].ID {
		t.Fatalf("replacement tasks=%#v old=%#v state=%#v", tasks, oldTask, state)
	}
}

func TestChangeProposalRecordsCancelledTaskAndAddedSuccessor(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "取消任务")
	proposedPlan := oneTaskProposal(mission.CompletionRequirements[0].ID)
	proposedPlan.Stages[0].Tasks[0] = PlanTask{
		ID: "task-new", Title: "新增实现", Objective: "采用独立新方案",
		Role: "implementation", DependsOn: []string{},
	}
	proposal, err := store.SaveChangeProposal(
		mission.ID, "codex-default", "停止原路径",
		ChangeProposalDocument{
			Summary: "取消原任务并新增任务", Level: "major",
			ProposedPlan: proposedPlan,
			TaskChanges: []TaskChange{
				{ExistingTaskID: task.ID, Action: "cancel", Reason: "原路径不可行"},
				{ProposedTaskID: "task-new", Action: "add", Reason: "采用新路径"},
			},
			EvidenceChanges:   []EvidenceChange{},
			RequirementImpact: "要求不变", SuggestedAction: "确认新路径",
		},
	)
	if err != nil {
		t.Fatalf("save cancel proposal: %v", err)
	}
	if _, err := store.DecideChangeProposal(
		proposal.ID, "approved", "目标负责人",
	); err != nil {
		t.Fatalf("approve cancel proposal: %v", err)
	}
	state, _ := store.GetChangeState(mission.ID)
	oldTask, _ := store.GetTask(task.ID)
	if oldTask.Status != "cancelled" || len(state.Relations) != 1 ||
		state.Relations[0].RelationType != "cancel" ||
		state.Relations[0].NewTaskID != "" {
		t.Fatalf("cancel audit old=%#v state=%#v", oldTask, state)
	}
}

func TestChangeProposalAPIUsesAdvisorAndReturnsStructuredProposal(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "参谋变更")
	document := ChangeProposalDocument{
		Summary: "保持当前方案", Level: "local",
		ProposedPlan: oneTaskProposal(mission.CompletionRequirements[0].ID),
		TaskChanges: []TaskChange{{
			ExistingTaskID: task.ID, ProposedTaskID: "task-1",
			Action: "unchanged", Reason: "只需记录偏差",
		}},
		EvidenceChanges:   []EvidenceChange{},
		RequirementImpact: "无影响", SuggestedAction: "保留当前任务",
	}
	raw, _ := json.Marshal(document)
	advisor := AdvisorGeneratorFunc(func(
		_ context.Context,
		request AdvisorRequest,
	) (string, error) {
		if request.RuntimeID != "codex-default" ||
			request.Prompt == "" {
			t.Fatalf("advisor request = %#v", request)
		}
		return string(raw), nil
	})
	server := httptest.NewServer(NewServer(
		store, WithAdvisorGenerator(advisor),
	).Handler())
	defer server.Close()
	response, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/change-proposals/generate",
		"application/json",
		bytes.NewBufferString(`{"reason":"执行结果出现偏差","runtime_id":"codex-default"}`),
	)
	if err != nil {
		t.Fatalf("generate change proposal: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var proposal ChangeProposal
	if err := json.NewDecoder(response.Body).Decode(&proposal); err != nil {
		t.Fatalf("decode proposal: %v", err)
	}
	if proposal.Reason != "执行结果出现偏差" ||
		proposal.ApprovalStatus != "proposed" ||
		proposal.Document.TaskChanges[0].ExistingTaskID != task.ID {
		t.Fatalf("proposal = %#v", proposal)
	}
}
