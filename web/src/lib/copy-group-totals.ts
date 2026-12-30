/*
 * Copyright (c) 2026, s0up and the autobrr contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

import type { Torrent } from "@/types"

type CopyValue = (torrent: Torrent) => number

function sum(members: Torrent[], value: CopyValue): number {
  return members.reduce((total, member) => total + Math.max(0, value(member)), 0)
}

function highest(members: Torrent[], value: CopyValue): number {
  return Math.max(...members.map(value))
}

function sumSwarms(members: Torrent[], value: CopyValue): number {
  const swarms = new Map<string, number>()
  for (const member of members) {
    swarms.set(member.hash, Math.max(swarms.get(member.hash) ?? 0, value(member)))
  }
  return [...swarms.values()].reduce((total, size) => total + size, 0)
}

function groupRatio(members: Torrent[]): number {
  const uploaded = sum(members, member => member.uploaded)
  const downloaded = sum(members, member => member.downloaded)
  const completed = highest(members, member => member.completed)
  const base = downloaded < completed * 0.01 ? completed : downloaded
  if (base > 0) return uploaded / base
  return uploaded > 0 ? -1 : 0
}

function distinctNames(members: Torrent[], names: (torrent: Torrent) => string[]): string {
  const distinct = new Set(members.flatMap(member => names(member).map(name => name.trim()).filter(Boolean)))
  return [...distinct].sort().join(", ")
}

function computeTotals(members: Torrent[]) {
  return {
    uploaded: sum(members, member => member.uploaded),
    downloaded: sum(members, member => member.downloaded),
    uploaded_session: sum(members, member => member.uploaded_session),
    downloaded_session: sum(members, member => member.downloaded_session),
    upspeed: sum(members, member => member.upspeed),
    dlspeed: sum(members, member => member.dlspeed),
    num_seeds: sum(members, member => member.num_seeds),
    num_leechs: sum(members, member => member.num_leechs),
    num_complete: sumSwarms(members, member => member.num_complete),
    num_incomplete: sumSwarms(members, member => member.num_incomplete),
    ratio: groupRatio(members),
    popularity: members.some(member => member.popularity !== undefined) ? sum(members, member => member.popularity ?? 0) : undefined,
    last_activity: highest(members, member => member.last_activity),
    time_active: highest(members, member => member.time_active),
    seeding_time: highest(members, member => member.seeding_time),
    category: distinctNames(members, member => [member.category]),
    tags: distinctNames(members, member => member.tags.split(",")),
  } satisfies Partial<Torrent>
}

const TOTAL_FIELDS: Record<keyof ReturnType<typeof computeTotals>, true> = {
  uploaded: true,
  downloaded: true,
  uploaded_session: true,
  downloaded_session: true,
  upspeed: true,
  dlspeed: true,
  num_seeds: true,
  num_leechs: true,
  num_complete: true,
  num_incomplete: true,
  ratio: true,
  popularity: true,
  last_activity: true,
  time_active: true,
  seeding_time: true,
  category: true,
  tags: true,
}

export function isCopyGroupTotal(field: string): boolean {
  return Object.hasOwn(TOTAL_FIELDS, field)
}

const totalsByTop = new WeakMap<Torrent, { members: Torrent[], totals: Torrent }>()

export function copyGroupTotals(top: Torrent, members: Torrent[]): Torrent {
  const known = totalsByTop.get(top)
  if (known && known.members.length === members.length && known.members.every((member, index) => member === members[index])) {
    return known.totals
  }
  const totals = { ...top, ...computeTotals(members) }
  totalsByTop.set(top, { members, totals })
  return totals
}
