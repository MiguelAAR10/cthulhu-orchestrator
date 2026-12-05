package missioncontrol

import (
	"maps"
	"slices"
	"strings"

	"orq/internal/panel"
)

type snapshotView struct {
	product     panel.ProductV1
	priorities  panel.Sourced[[]string]
	backlog     panel.BacklogV1
	workstreams panel.Sourced[[]panel.WorkstreamV1]
	decisions   panel.Sourced[[]panel.DecisionV1]
	evidence    panel.Sourced[[]panel.EvidenceV1]
	resources   panel.ResourcesV1
	models      panel.Sourced[[]string]
	ideas       panel.Sourced[[]string]

	// Replacement can make distinct IDs look alike. Keep their original
	// identities for navigation and associations between rows and dossiers.
	workstreamIDs []string
	decisionIDs   []string
	evidenceIDs   []string
	taskIDs       []string
}

func (m *Model) setSnapshot(v panel.ViewV1) {
	s := snapshotView{
		product: v.Product, priorities: v.Priorities, backlog: v.Backlog,
		workstreams: v.Workstreams, decisions: v.Decisions, evidence: v.Evidence,
		resources: v.Resources, ideas: v.Ideas,
	}
	for _, ws := range v.Workstreams.Value {
		s.workstreamIDs = append(s.workstreamIDs, ws.ID.Value)
	}
	for _, decision := range v.Decisions.Value {
		s.decisionIDs = append(s.decisionIDs, decision.WorkstreamID.Value)
	}
	for _, evidence := range v.Evidence.Value {
		var id string
		if isDeliveryReceipt(evidence) {
			id = evidence.Path.Source
		} else if evidence.SHA.Value != nil {
			id = *evidence.SHA.Value
		}
		s.evidenceIDs = append(s.evidenceIDs, id)
	}
	for _, task := range v.Backlog.Items.Value {
		s.taskIDs = append(s.taskIDs, task.ID.Value)
	}
	s.sanitizeText(v.Models)
	m.snapshot = s
	m.rows = selectableRows(s)
}

func (s *snapshotView) sanitizeText(models panel.Sourced[map[string]string]) {
	s.product.Name = sanitizeSourced(s.product.Name, sanitizeNullableText)
	s.product.Purpose = sanitizeSourced(s.product.Purpose, sanitizeNullableText)
	s.priorities = sanitizeList(s.priorities, sanitizeSingleLine)
	s.backlog.Items = sanitizeList(s.backlog.Items, func(v panel.BacklogItemV1) panel.BacklogItemV1 {
		v.ID = sanitizeSourced(v.ID, sanitizeSingleLine)
		v.Title = sanitizeSourced(v.Title, sanitizeNullableText)
		v.Status = sanitizeSourced(v.Status, sanitizeNullableText)
		v.Dependencies = sanitizeList(v.Dependencies, sanitizeSingleLine)
		return v
	})
	s.workstreams = sanitizeList(s.workstreams, func(v panel.WorkstreamV1) panel.WorkstreamV1 {
		v.ID = sanitizeSourced(v.ID, sanitizeSingleLine)
		v.Name = sanitizeSourced(v.Name, sanitizeNullableText)
		v.Branch = sanitizeSourced(v.Branch, sanitizeNullableText)
		v.OwnerRole = sanitizeSourced(v.OwnerRole, sanitizeNullableText)
		v.State = sanitizeSourced(v.State, sanitizeNullableText)
		v.LastActivity = sanitizeSourced(v.LastActivity, sanitizeNullableText)
		return v
	})
	s.decisions = sanitizeList(s.decisions, func(v panel.DecisionV1) panel.DecisionV1 {
		v.WorkstreamID = sanitizeSourced(v.WorkstreamID, sanitizeSingleLine)
		v.Kind = sanitizeSourced(v.Kind, sanitizeSingleLine)
		return v
	})
	s.evidence = sanitizeList(s.evidence, func(v panel.EvidenceV1) panel.EvidenceV1 {
		v.SHA = sanitizeSourced(v.SHA, sanitizeNullableText)
		v.Verdict = sanitizeSourced(v.Verdict, sanitizeNullableText)
		v.Path = sanitizeSourced(v.Path, sanitizeNullableText)
		return v
	})
	s.resources.RAMFreeBytes.Source = sanitizeSingleLine(s.resources.RAMFreeBytes.Source)
	s.resources.RAMTotalBytes.Source = sanitizeSingleLine(s.resources.RAMTotalBytes.Source)
	s.resources.LiveAgents = sanitizeList(s.resources.LiveAgents, func(v panel.AgentV1) panel.AgentV1 {
		v.Name = sanitizeSourced(v.Name, sanitizeSingleLine)
		v.LastSeen = sanitizeSourced(v.LastSeen, sanitizeNullableText)
		return v
	})
	s.models.Source = sanitizeSingleLine(models.Source)
	// Keep one entry per original role, even when two roles render identically.
	if models.Value != nil {
		s.models.Value = make([]string, 0, len(models.Value))
		for _, role := range slices.Sorted(maps.Keys(models.Value)) {
			value := strings.TrimSpace(sanitizeSingleLine(models.Value[role]))
			s.models.Value = append(s.models.Value, sanitizeSingleLine(role)+":"+value)
		}
	}
	s.ideas = sanitizeList(s.ideas, sanitizeSingleLine)
}

func sanitizeSourced[T any](v panel.Sourced[T], sanitize func(T) T) panel.Sourced[T] {
	return panel.Sourced[T]{Value: sanitize(v.Value), Source: sanitizeSingleLine(v.Source)}
}

func sanitizeList[T any](v panel.Sourced[[]T], sanitize func(T) T) panel.Sourced[[]T] {
	v.Value = slices.Clone(v.Value)
	for i, value := range v.Value {
		v.Value[i] = sanitize(value)
	}
	v.Source = sanitizeSingleLine(v.Source)
	return v
}

func sanitizeNullableText(v *string) *string {
	if v == nil {
		return nil
	}
	s := sanitizeSingleLine(*v)
	return &s
}

func (s snapshotView) pendingDecisions() map[string]panel.DecisionV1 {
	out := make(map[string]panel.DecisionV1, len(s.decisions.Value))
	for i, d := range s.decisions.Value {
		if id := s.decisionIDs[i]; id != "" {
			out[id] = d
		}
	}
	return out
}

func (s snapshotView) findWorkstream(id string) (panel.WorkstreamV1, bool) {
	if i := slices.Index(s.workstreamIDs, id); i >= 0 {
		return s.workstreams.Value[i], true
	}
	return panel.WorkstreamV1{}, false
}
