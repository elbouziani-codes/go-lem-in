import { CSSProperties, useMemo } from "react";
import { Farm, Turn } from "../lib/simulation";
import { indexPlayback, playbackAt } from "../lib/playback";

type Props = { farm: Farm; turns: Turn[]; step: number; playing: boolean; duration: number; playback: ReturnType<typeof indexPlayback> };

export function FarmGraph({ farm, turns, step, playing, duration, playback }: Props) {
  const points = useMemo(() => {
    const xs = farm.rooms.map((room) => room.x);
    const ys = farm.rooms.map((room) => room.y);
    const minX = Math.min(...xs), maxX = Math.max(...xs);
    const minY = Math.min(...ys), maxY = Math.max(...ys);
    const width = maxX - minX, height = maxY - minY;
    const scale = Math.min(width ? 760 / width : Infinity, height ? 360 / height : Infinity);
    const safeScale = Number.isFinite(scale) ? scale : 1;
    return new Map(farm.rooms.map((room) => [room.name, {
      x: 450 + (room.x - (minX + maxX) / 2) * safeScale,
      y: 250 + (room.y - (minY + maxY) / 2) * safeScale,
    }]));
  }, [farm]);

  const { waiting, arrived, stationary, moves } = useMemo(
    () => playbackAt(playback, turns, step), [playback, turns, step],
  );

  return (
    <svg className="farm-svg" viewBox="0 0 900 500" role="img" aria-label={`Ant farm with ${farm.rooms.length} rooms. ${arrived} of ${farm.ants} ants arrived.`}>
      <defs>
        <pattern id="dots" width="22" height="22" patternUnits="userSpaceOnUse"><circle cx="1" cy="1" r="1" fill="#d7e4df" /></pattern>
      </defs>
      <rect width="900" height="500" fill="url(#dots)" />
      {farm.links.map((link) => {
        const from = points.get(link.from), to = points.get(link.to);
        return from && to ? <line key={`${link.from}-${link.to}`} x1={from.x} y1={from.y} x2={to.x} y2={to.y} className="tunnel" /> : null;
      })}
      {farm.rooms.map((room) => {
        const point = points.get(room.name)!;
        const isStart = room.name === farm.start, isEnd = room.name === farm.end;
        return <g key={room.name} transform={`translate(${point.x} ${point.y})`}>
          {(isStart || isEnd) && <circle r="31" className={isEnd ? "room-halo end-halo" : "room-halo"} />}
          <circle r={isStart || isEnd ? 21 : 12} className={isEnd ? "room-node end-node" : isStart ? "room-node start-node" : "room-node"} />
          {(isStart || isEnd) && <text className="room-count" textAnchor="middle" dy="5">{isStart ? waiting : arrived}</text>}
          <text className="room-label" textAnchor="middle" y={isStart || isEnd ? 51 : 31}>{room.name}</text>
        </g>;
      })}
      {stationary.map(({ ant, room }) => {
        const point = points.get(room);
        return point ? <circle key={`still-${ant}`} className="ant-dot" cx={point.x} cy={point.y} r="7"><title>Ant {ant}</title></circle> : null;
      })}
      {moves.map((move) => {
        const from = points.get(move.from), to = points.get(move.to);
        if (!from || !to) return null;
        const style = { "--move-x": `${to.x - from.x}px`, "--move-y": `${to.y - from.y}px`, "--duration": `${duration}ms` } as CSSProperties;
        return <circle key={`${step}-${move.ant}`} className={`ant-dot ${playing ? "ant-moving" : ""}`} cx={playing ? from.x : to.x} cy={playing ? from.y : to.y} r="7" style={style}><title>Ant {move.ant}: {move.from} to {move.to}</title></circle>;
      })}
    </svg>
  );
}
