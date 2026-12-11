import type { Farm, Move, Turn } from "./simulation";

type StationaryAnt = { ant: number; room: string };
type LastMove = { step: number; room: string };

// Build an index once so playback and random seeks do not rescan earlier turns.
export function indexPlayback(farm: Farm, turns: Turn[]) {
  const waiting = [farm.ants];
  const arrived = [0];
  const arrivals = [0];
  const lastMoves = new Map<number, LastMove>();
  const stationary = new Map<number, StationaryAnt[]>();

  function addInterval(start: number, end: number, ant: StationaryAnt, node = 1, left = 1, right = turns.length) {
    if (start > end || start > right || end < left) return;
    if (start <= left && right <= end) {
      const entries = stationary.get(node);
      if (entries) entries.push(ant);
      else stationary.set(node, [ant]);
      return;
    }
    const mid = Math.floor((left + right) / 2);
    addInterval(start, end, ant, node * 2, left, mid);
    addInterval(start, end, ant, node * 2 + 1, mid + 1, right);
  }

  for (let step = 1; step <= turns.length; step++) {
    let nextWaiting = waiting[step - 1];
    let nextArrived = arrived[step - 1];
    let nextArrivals = arrivals[step - 1];
    for (const move of turns[step - 1].moves) {
      const previous = lastMoves.get(move.ant);
      if (!previous) nextWaiting--;
      else {
        if (previous.room === farm.end) nextArrived--;
        if (previous.room !== farm.start && previous.room !== farm.end) {
          addInterval(previous.step + 1, step - 1, { ant: move.ant, room: previous.room });
        }
      }
      if (move.to === farm.end) { nextArrived++; nextArrivals++; }
      lastMoves.set(move.ant, { step, room: move.to });
    }
    waiting.push(nextWaiting);
    arrived.push(nextArrived);
    arrivals.push(nextArrivals);
  }
  for (const [ant, last] of lastMoves) {
    if (last.room !== farm.start && last.room !== farm.end) {
      addInterval(last.step + 1, turns.length, { ant, room: last.room });
    }
  }

  return { waiting, arrived, arrivals, stationary, length: turns.length };
}

export function playbackAt(index: ReturnType<typeof indexPlayback>, turns: Turn[], step: number) {
  const stationary: StationaryAnt[] = [];
  if (step > 0 && step <= index.length) {
    let node = 1, left = 1, right = index.length;
    while (true) {
      const entries = index.stationary.get(node);
      if (entries) stationary.push(...entries);
      if (left === right) break;
      const mid = Math.floor((left + right) / 2);
      if (step <= mid) { node *= 2; right = mid; }
      else { node = node * 2 + 1; left = mid + 1; }
    }
  }
  const moves: Move[] = step > 0 ? turns[step - 1]?.moves ?? [] : [];
  return { waiting: index.waiting[step], arrived: index.arrived[step], stationary, moves };
}
