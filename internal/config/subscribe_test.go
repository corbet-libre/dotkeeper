// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

package config

import (
	"testing"
	"time"
)

// TestStateV2SubscriptionsRoundTrip pins the persistence of
// imperative subscriptions: `dotkeeper subscribe` appends to
// state.Subscriptions and writes the file, so WriteStateV2 must
// serialise the [[subscriptions]] section. A writer that drops
// them silently discards the subscription on the next state
// rewrite (peer add, push record, presence tick).
func TestStateV2SubscriptionsRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmp)

	addedAt := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	original := &StateV2{
		SchemaVersion: 2,
		Subscriptions: []SubscriptionEntry{
			{Canonical: "github.com/foo/rag", Path: "/code/rag", AddedAt: addedAt},
			{Name: "dotfiles", AddedAt: addedAt},
		},
	}

	if err := WriteStateV2(original); err != nil {
		t.Fatalf("WriteStateV2: %v", err)
	}
	loaded, err := LoadStateV2()
	if err != nil {
		t.Fatalf("LoadStateV2: %v", err)
	}
	if loaded == nil {
		t.Fatal("LoadStateV2 returned nil")
	}
	if len(loaded.Subscriptions) != 2 {
		t.Fatalf("Subscriptions len = %d, want 2", len(loaded.Subscriptions))
	}
	if loaded.Subscriptions[0].Canonical != "github.com/foo/rag" {
		t.Errorf("Subscriptions[0].Canonical = %q, want github.com/foo/rag", loaded.Subscriptions[0].Canonical)
	}
	if loaded.Subscriptions[0].Path != "/code/rag" {
		t.Errorf("Subscriptions[0].Path = %q, want /code/rag", loaded.Subscriptions[0].Path)
	}
	if !loaded.Subscriptions[0].AddedAt.Equal(addedAt) {
		t.Errorf("Subscriptions[0].AddedAt = %v, want %v", loaded.Subscriptions[0].AddedAt, addedAt)
	}
	if loaded.Subscriptions[1].Name != "dotfiles" {
		t.Errorf("Subscriptions[1].Name = %q, want dotfiles", loaded.Subscriptions[1].Name)
	}
}

// TestMergeSubscriptionsDeclarativeWins pins the precedence
// invariant: when the same identity exists in both
// machine.toml and state.toml, the machine.toml entry takes
// precedence. Without this rule, an imperatively-added
// subscription could silently override the operator's
// declarative config, defeating the point of having a flake.
func TestMergeSubscriptionsDeclarativeWins(t *testing.T) {
	decl := []SubscriptionEntry{
		{Canonical: "github.com/foo/rag", Path: "/decl/path"},
	}
	imp := []SubscriptionEntry{
		{Canonical: "github.com/foo/rag", Path: "/imp/path"},
	}
	out := MergeSubscriptions(decl, imp)
	if len(out) != 1 {
		t.Fatalf("expected 1 entry after dedup, got %d", len(out))
	}
	if out[0].Path != "/decl/path" {
		t.Errorf("declarative should win on conflict; got Path=%q", out[0].Path)
	}
}

func TestMergeSubscriptionsUnion(t *testing.T) {
	decl := []SubscriptionEntry{
		{Canonical: "github.com/foo/rag"},
	}
	imp := []SubscriptionEntry{
		{Canonical: "github.com/foo/cv"},
		{Name: "dotfiles"}, // non-git, name-keyed
	}
	out := MergeSubscriptions(decl, imp)
	if len(out) != 3 {
		t.Fatalf("expected 3 entries, got %d: %+v", len(out), out)
	}
	// First entry should be the declarative one (order preserved).
	if out[0].Canonical != "github.com/foo/rag" {
		t.Errorf("first entry should be declarative; got %+v", out[0])
	}
}

// TestMergeSubscriptionsCanonicalAndNameAreDistinct — a Canonical
// of "rag" and a Name of "rag" must not dedup against each other.
// They live in different identity namespaces.
func TestMergeSubscriptionsCanonicalAndNameAreDistinct(t *testing.T) {
	out := MergeSubscriptions(
		[]SubscriptionEntry{{Canonical: "rag"}},
		[]SubscriptionEntry{{Name: "rag"}},
	)
	if len(out) != 2 {
		t.Errorf("Canonical 'rag' and Name 'rag' should be distinct; got %d entries", len(out))
	}
}

// TestMergeSubscriptionsSkipsBlank — entries with neither
// Canonical nor Name (zero value) are silently dropped rather
// than included. Defensive — callers should validate before
// passing in, but a stray zero entry shouldn't crash the merge.
func TestMergeSubscriptionsSkipsBlank(t *testing.T) {
	out := MergeSubscriptions(
		[]SubscriptionEntry{{}, {Canonical: "github.com/foo/rag"}},
		nil,
	)
	if len(out) != 1 {
		t.Errorf("blank entry should be skipped; got %d entries", len(out))
	}
}

// TestMergeSubscriptionsIntraSliceDedup — two entries with the
// same key inside the SAME slice still dedup (first wins).
// Catches the case where Nix generates the same subscription
// twice from overlapping templates.
func TestMergeSubscriptionsIntraSliceDedup(t *testing.T) {
	decl := []SubscriptionEntry{
		{Canonical: "github.com/foo/rag", Path: "/first"},
		{Canonical: "github.com/foo/rag", Path: "/second"},
	}
	out := MergeSubscriptions(decl, nil)
	if len(out) != 1 {
		t.Fatalf("intra-slice duplicate should dedup; got %d", len(out))
	}
	if out[0].Path != "/first" {
		t.Errorf("first occurrence should win; got Path=%q", out[0].Path)
	}
}
