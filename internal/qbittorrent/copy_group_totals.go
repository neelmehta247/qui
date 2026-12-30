// Copyright (c) 2026, s0up and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package qbittorrent

import (
	"slices"
	"strings"

	qbt "github.com/autobrr/go-qbittorrent"
)

var copyGroupTotals = map[string]func(top *qbt.Torrent, members []*qbt.Torrent){
	"uploaded": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.Uploaded = sumCopies(members, func(t *qbt.Torrent) int64 { return t.Uploaded })
	},
	"downloaded": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.Downloaded = sumCopies(members, func(t *qbt.Torrent) int64 { return t.Downloaded })
	},
	"uploaded_session": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.UploadedSession = sumCopies(members, func(t *qbt.Torrent) int64 { return t.UploadedSession })
	},
	"downloaded_session": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.DownloadedSession = sumCopies(members, func(t *qbt.Torrent) int64 { return t.DownloadedSession })
	},
	"upspeed": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.UpSpeed = sumCopies(members, func(t *qbt.Torrent) int64 { return t.UpSpeed })
	},
	"dlspeed": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.DlSpeed = sumCopies(members, func(t *qbt.Torrent) int64 { return t.DlSpeed })
	},
	"num_seeds": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.NumSeeds = sumCopies(members, func(t *qbt.Torrent) int64 { return max(0, t.NumSeeds) })
	},
	"num_leechs": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.NumLeechs = sumCopies(members, func(t *qbt.Torrent) int64 { return max(0, t.NumLeechs) })
	},
	"num_complete": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.NumComplete = sumSwarms(members, func(t *qbt.Torrent) int64 { return t.NumComplete })
	},
	"num_incomplete": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.NumIncomplete = sumSwarms(members, func(t *qbt.Torrent) int64 { return t.NumIncomplete })
	},
	"popularity": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.Popularity = sumCopies(members, func(t *qbt.Torrent) float64 { return max(0, t.Popularity) })
	},
	"ratio": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.Ratio = copyGroupRatio(members)
	},
	"last_activity": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.LastActivity = maxCopy(members, func(t *qbt.Torrent) int64 { return t.LastActivity })
	},
	"time_active": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.TimeActive = maxCopy(members, func(t *qbt.Torrent) int64 { return t.TimeActive })
	},
	"seeding_time": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.SeedingTime = maxCopy(members, func(t *qbt.Torrent) int64 { return t.SeedingTime })
	},
	"category": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.Category = distinctNames(members, func(t *qbt.Torrent) []string { return []string{t.Category} })
	},
	"tags": func(top *qbt.Torrent, members []*qbt.Torrent) {
		top.Tags = distinctNames(members, func(t *qbt.Torrent) []string { return strings.Split(t.Tags, ",") })
	},
}

func sumCopies[N int64 | float64](members []*qbt.Torrent, value func(*qbt.Torrent) N) N {
	var total N
	for _, t := range members {
		total += value(t)
	}
	return total
}

func maxCopy(members []*qbt.Torrent, value func(*qbt.Torrent) int64) int64 {
	highest := value(members[0])
	for _, t := range members[1:] {
		highest = max(highest, value(t))
	}
	return highest
}

func distinctNames(members []*qbt.Torrent, names func(*qbt.Torrent) []string) string {
	var distinct []string
	for _, t := range members {
		for _, name := range names(t) {
			if name = strings.TrimSpace(name); name != "" {
				distinct = append(distinct, name)
			}
		}
	}
	slices.Sort(distinct)
	return strings.Join(slices.Compact(distinct), ", ")
}

func sumSwarms(members []*qbt.Torrent, value func(*qbt.Torrent) int64) int64 {
	swarms := make(map[string]int64, len(members))
	for _, t := range members {
		swarms[t.Hash] = max(swarms[t.Hash], value(t))
	}
	var total int64
	for _, size := range swarms {
		total += size
	}
	return total
}

func copyGroupRatio(members []*qbt.Torrent) float64 {
	uploaded := sumCopies(members, func(t *qbt.Torrent) int64 { return t.Uploaded })
	downloaded := sumCopies(members, func(t *qbt.Torrent) int64 { return t.Downloaded })
	completed := maxCopy(members, func(t *qbt.Torrent) int64 { return t.Completed })
	if float64(downloaded) < float64(completed)*0.01 {
		downloaded = completed
	}
	switch {
	case downloaded > 0:
		return float64(uploaded) / float64(downloaded)
	case uploaded > 0:
		return -1
	default:
		return 0
	}
}

func sortCopyGroupsByTotal(layout *copyGroupLayout, torrent func(i int) *qbt.Torrent, column string, desc, hidesHash bool) {
	setTotal, ok := copyGroupTotals[column]
	if !ok || len(layout.starts) == len(layout.order) {
		return
	}
	tops := make([]*qbt.Torrent, len(layout.starts))
	var members []*qbt.Torrent
	for slot := range tops {
		rows := layout.order[layout.starts[slot]:layout.end(slot)]
		tops[slot] = torrent(rows[0])
		if len(rows) == 1 {
			continue
		}
		members = members[:0]
		for _, row := range rows {
			members = append(members, torrent(row))
		}
		top := *tops[slot]
		setTotal(&top, members)
		tops[slot] = &top
	}
	tie := tieFor(tops, hidesHash, func(a, b int) int { return a - b })
	var compare func(a, b int) int
	if column == "last_activity" {
		compare = timestampOrder(tops, desc, hidesHash, tie, false, lastActivityMinute)
	} else {
		compare = torrentFieldOrder(tops, column, desc, hidesHash, tie, false)
	}
	layout.slots = make([]int, len(tops))
	for slot := range layout.slots {
		layout.slots[slot] = slot
	}
	slices.SortFunc(layout.slots, compare)
}
