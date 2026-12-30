// Copyright (c) 2026, s0up and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package qbittorrent

import (
	"testing"

	qbt "github.com/autobrr/go-qbittorrent"
	"github.com/stretchr/testify/require"
)

func TestCopyGroupsSortByTotal(t *testing.T) {
	t.Parallel()

	single, main, copied := copyGroupHash("a1"), copyGroupHash("b1"), copyGroupHash("c1")
	groups := NewCopyGroups(map[int]map[string]uint64{1: {main: copyGroupKaiju, copied: copyGroupKaiju}}, nil, []int{1})
	sm := NewSyncManager(nil, nil)

	tests := []struct {
		name                 string
		column               string
		single, main, copied qbt.Torrent
		wantSingleFirst      bool
	}{
		{
			name: "uploads add up", column: "uploaded",
			single: qbt.Torrent{Uploaded: 20}, main: qbt.Torrent{Uploaded: 10}, copied: qbt.Torrent{Uploaded: 15},
		},
		{
			name: "the ratio reads both totals", column: "ratio", wantSingleFirst: true,
			single: qbt.Torrent{Ratio: 3},
			main:   qbt.Torrent{Uploaded: 1000, Downloaded: 1000, Completed: 1000, Ratio: 1},
			copied: qbt.Torrent{Uploaded: 1500, Completed: 1000, Ratio: 9999},
		},
		{
			name: "copies without a download divide by the completed size", column: "ratio",
			single: qbt.Torrent{Ratio: 2},
			main:   qbt.Torrent{Uploaded: 1000, Completed: 1000, Ratio: 1},
			copied: qbt.Torrent{Uploaded: 1500, Completed: 1000, Ratio: 1.5},
		},
		{
			name: "an unknown swarm counts as empty", column: "num_complete",
			single: qbt.Torrent{NumComplete: 4}, main: qbt.Torrent{NumComplete: -1}, copied: qbt.Torrent{NumComplete: 5},
		},
		{
			name: "seeding time takes the longest copy", column: "seeding_time", wantSingleFirst: true,
			single: qbt.Torrent{SeedingTime: 15}, main: qbt.Torrent{SeedingTime: 10}, copied: qbt.Torrent{SeedingTime: 8},
		},
		{
			name: "last activity takes the latest copy", column: "last_activity",
			single: qbt.Torrent{LastActivity: 6000}, main: qbt.Torrent{LastActivity: 600}, copied: qbt.Torrent{LastActivity: 60000},
		},
		{
			name: "tags sort by the list of all copies", column: "tags", wantSingleFirst: true,
			single: qbt.Torrent{Tags: "b"}, main: qbt.Torrent{Tags: "z, a"}, copied: qbt.Torrent{Tags: "a"},
		},
		{
			name: "a date keeps the first-sorted copy", column: "added_on",
			single: qbt.Torrent{AddedOn: 20}, main: qbt.Torrent{AddedOn: 10}, copied: qbt.Torrent{AddedOn: 30},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.single.Hash, tt.main.Hash, tt.copied.Hash = single, main, copied
			rows := []*qbt.Torrent{&tt.single, &tt.main, &tt.copied}
			sm.sortTorrents(rows, tt.column, true, false, nil)
			page, hasMore := collapseInstanceTorrents(rows, 1, groups, &TorrentListView{Sort: tt.column, Order: "desc", Limit: 1})
			require.True(t, hasMore)
			if tt.wantSingleFirst {
				require.Len(t, page, 1)
				require.Equal(t, single, rows[page[0].row].Hash)
				return
			}
			require.Len(t, page, 2)
			require.NotNil(t, page[0].group)
		})
	}
}

func TestSumSwarmsCountsOneHashOnce(t *testing.T) {
	t.Parallel()

	seeds := func(t *qbt.Torrent) int64 { return t.NumComplete }
	require.Equal(t, int64(17), sumSwarms([]*qbt.Torrent{
		{Hash: copyGroupHash("a1"), NumComplete: 10},
		{Hash: copyGroupHash("a1"), NumComplete: 12},
		{Hash: copyGroupHash("b1"), NumComplete: 5},
	}, seeds))
}
