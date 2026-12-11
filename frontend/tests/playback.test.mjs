import assert from 'node:assert/strict';
import test from 'node:test';
import { indexPlayback, playbackAt } from '../lib/playback.ts';

const farm = { ants: 5, start: 's', end: 'e' };
const turn = (...moves) => ({ type: 'turn', moves: moves.map(([ant, from, to]) => ({ ant, from, to })) });
const turns = [
  turn([1, 's', 'a'], [2, 's', 'e']),
  turn([3, 's', 'b']),
  turn([1, 'a', 'e']),
  turn([3, 'b', 'a'], [4, 's', 'b']),
  turn([3, 'a', 'e']),
];

function expected(step) {
  const positions = new Map();
  let totalArrivals = 0;
  for (const { moves } of turns.slice(0, step)) {
    for (const move of moves) {
      positions.set(move.ant, move.to);
      if (move.to === farm.end) totalArrivals++;
    }
  }
  const moves = turns[step - 1]?.moves ?? [];
  const moving = new Set(moves.map((move) => move.ant));
  const stationary = [...positions].filter(([ant, room]) => room !== farm.start && room !== farm.end && !moving.has(ant)).map(([ant, room]) => ({ ant, room }));
  return { waiting: farm.ants - positions.size, arrived: [...positions.values()].filter((room) => room === farm.end).length, totalArrivals, stationary, moves };
}

test('playback matches recorded positions on forward, backward and random seeks', () => {
  const index = indexPlayback(farm, turns);
  for (const step of [0, 1, 2, 3, 4, 5, 2, 0, 5, 3]) {
    const actual = playbackAt(index, turns, step);
    const want = expected(step);
    assert.equal(actual.waiting, want.waiting);
    assert.equal(actual.arrived, want.arrived);
    assert.equal(index.arrivals[step], want.totalArrivals);
    assert.deepEqual(actual.stationary.sort((a, b) => a.ant - b.ant), want.stationary.sort((a, b) => a.ant - b.ant));
    assert.deepEqual(actual.moves, want.moves);
  }
});

test('empty simulation starts with all ants waiting', () => {
  const index = indexPlayback(farm, []);
  assert.deepEqual(playbackAt(index, [], 0), { waiting: 5, arrived: 0, stationary: [], moves: [] });
});
