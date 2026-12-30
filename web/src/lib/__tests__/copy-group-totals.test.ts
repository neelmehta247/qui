/*
 * Copyright (c) 2026, s0up and the autobrr contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

import { useCopyGroupRows } from "@/hooks/useCopyGroupRows"
import { COLLAPSED_COPY_GROUPS, withSortedField } from "@/lib/copy-groups"
import { EMPTY_SELECTION } from "@/lib/torrent-selection"
import { makeTorrent } from "@/test/mockTorrent"
import type { Torrent } from "@/types"
import { renderHook } from "@testing-library/react"
import { describe, expect, it } from "vitest"

const HASH_A = "a".repeat(40)
const HASH_B = "b".repeat(40)

function group(main: Partial<Torrent>, copy: Partial<Torrent>): Torrent[] {
  return [
    makeTorrent({ hash: HASH_A, ...main, copy_group: { id: "1", first_sorted: { instance_id: 1, hash: HASH_B } } }),
    makeTorrent({ hash: HASH_B, ...copy, copy_group: { id: "1" } }),
  ]
}

function totalsOf(rows: Torrent[], expansion = COLLAPSED_COPY_GROUPS): Torrent | undefined {
  const params = { rows, expansion, selection: EMPTY_SELECTION, getSelectionIdentity: (row: Torrent) => row.hash }
  return renderHook(() => useCopyGroupRows(params)).result.current.describeRow(rows[0]).totals
}

describe("Copy group totals", () => {
  it("adds up transfers and keeps the size and the name of the top row", () => {
    const totals = totalsOf(group(
      { name: "Top", size: 1000, completed: 1000, downloaded: 1000, uploaded: 1000, num_seeds: 1, num_complete: -1, seeding_time: 50 },
      { name: "Copy", size: 1000, completed: 1000, downloaded: 0, uploaded: 1500, num_seeds: 2, num_complete: 7, seeding_time: 20 }
    ))
    expect(totals).toMatchObject({ name: "Top", size: 1000, downloaded: 1000, uploaded: 2500, ratio: 2.5, num_seeds: 3, num_complete: 7, seeding_time: 50 })
  })

  it.each([
    { name: "no copy downloaded", completed: 1000, uploaded: 500, want: 1 },
    { name: "no data at all", completed: 0, uploaded: 0, want: 0 },
    { name: "an upload without data", completed: 0, uploaded: 500, want: -1 },
  ])("gives the ratio with $name", ({ completed, uploaded, want }) => {
    expect(totalsOf(group({ completed, uploaded, downloaded: 0 }, { completed, uploaded, downloaded: 0 }))?.ratio).toBe(want)
  })

  it("counts the swarm of one hash on two instances one time", () => {
    const totals = totalsOf(group({ num_seeds: 1, num_complete: 10 }, { hash: HASH_A, num_seeds: 2, num_complete: 12 }))
    expect(totals).toMatchObject({ num_seeds: 3, num_complete: 12 })
  })

  it("lists each category and tag of the copies one time", () => {
    const totals = totalsOf(group({ category: "movies", tags: "keep, hd" }, { category: "cross-seed", tags: "hd, injected" }))
    expect(totals).toMatchObject({ category: "cross-seed, movies", tags: "hd, injected, keep" })
  })

  it("keeps the same object until a copy changes", () => {
    const rows = group({ uploaded: 1 }, { uploaded: 2 })
    const before = totalsOf(rows)
    expect(totalsOf([...rows])).toBe(before)
    expect(totalsOf([rows[0], { ...rows[1], uploaded: 5 }])?.uploaded).toBe(6)
  })

  it("gives an open group no totals, so that each row shows its own values", () => {
    expect(totalsOf(group({ uploaded: 1 }, { uploaded: 2 }), new Set(["1"]))).toBeUndefined()
  })

  it("shows the first-sorted copy only in a column without a total", () => {
    const [top, copy] = group({ uploaded: 1, added_on: 1 }, { uploaded: 2, added_on: 2 })
    expect(withSortedField(top, copy, "uploaded").uploaded).toBe(1)
    expect(withSortedField(top, copy, "added_on").added_on).toBe(2)
  })
})
