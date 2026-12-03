package panel

import "strings"

// Sourced pairs a value with its provenance. Nullable fields use pointers, slices, or maps.
type Sourced[T any] struct {
	Value  T      `json:"value"`
	Source string `json:"source"`
}

type ViewV1 struct {
	SchemaVersion int                        `json:"schemaVersion"`
	Product       ProductV1                  `json:"product"`
	Priorities    Sourced[[]string]          `json:"priorities"`
	Backlog       BacklogV1                  `json:"backlog"`
	Workstreams   Sourced[[]WorkstreamV1]    `json:"workstreams"`
	Decisions     Sourced[[]DecisionV1]      `json:"decisions"`
	Evidence      Sourced[[]EvidenceV1]      `json:"evidence"`
	Resources     ResourcesV1                `json:"resources"`
	Models        Sourced[map[string]string] `json:"models"`
	Ideas         Sourced[[]string]          `json:"ideas"`
}

type ProductV1 struct {
	Name    Sourced[*string] `json:"name"`
	Purpose Sourced[*string] `json:"purpose"`
}

type BacklogV1 struct {
	Items Sourced[[]BacklogItemV1] `json:"items"`
}

type BacklogItemV1 struct {
	ID           Sourced[string]   `json:"id"`
	Title        Sourced[*string]  `json:"title"`
	Status       Sourced[*string]  `json:"status"`
	Dependencies Sourced[[]string] `json:"dependencies"`
}

type WorkstreamV1 struct {
	ID           Sourced[string]  `json:"id"`
	Name         Sourced[*string] `json:"name"`
	Branch       Sourced[*string] `json:"branch"`
	OwnerRole    Sourced[*string] `json:"ownerRole"`
	State        Sourced[*string] `json:"state"`
	LastActivity Sourced[*string] `json:"lastActivity"`
}

type DecisionV1 struct {
	WorkstreamID Sourced[string] `json:"workstreamId"`
	Kind         Sourced[string] `json:"kind"`
}

type EvidenceV1 struct {
	SHA     Sourced[*string] `json:"sha"`
	Verdict Sourced[*string] `json:"verdict"`
	Path    Sourced[*string] `json:"path"`
}

type ResourcesV1 struct {
	RAMFreeBytes  Sourced[*uint64]   `json:"ramFreeBytes"`
	RAMTotalBytes Sourced[*uint64]   `json:"ramTotalBytes"`
	LiveAgents    Sourced[[]AgentV1] `json:"liveAgents"`
}

type AgentV1 struct {
	Name     Sourced[string]  `json:"name"`
	LastSeen Sourced[*string] `json:"lastSeen"`
}

const unrecorded = "unrecorded"

func sourced[T any](value T, source string) Sourced[T] {
	return Sourced[T]{Value: value, Source: source}
}

func textValue(value, source string) Sourced[*string] {
	if strings.TrimSpace(value) == "" {
		return sourced[*string](nil, source)
	}
	return sourced(&value, source)
}
