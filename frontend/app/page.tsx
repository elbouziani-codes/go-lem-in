"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { FarmGraph } from "../components/FarmGraph";
import { indexPlayback } from "../lib/playback";
import { Algorithm, EXAMPLE_FARM, EXAMPLE_MAP, Farm, ServerEvent, Turn } from "../lib/simulation";

const WS_URL = process.env.NEXT_PUBLIC_WS_URL || "ws://127.0.0.1:8080/ws";
const ALGORITHM_HELP: Record<Algorithm, string> = {
  optimal: "Uses multiple paths to move the colony efficiently.",
  bfs: "Finds a shortest path and sends ants along it.",
  dfs: "Explores depth-first and sends ants along the first path found.",
};

function Icon({ name, size = 18 }: { name: string; size?: number }) {
  const paths: Record<string, React.ReactNode> = {
    play: <path d="m8 5 11 7-11 7z" fill="currentColor" stroke="none" />,
    pause: <><path d="M8 5v14M16 5v14" strokeWidth="3" /></>,
    reset: <><path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5" /></>,
    arrow: <path d="m9 5 7 7-7 7" />,
    back: <><path d="m14 6-6 6 6 6" /><path d="M6 6v12" /></>,
    forward: <><path d="m10 6 6 6-6 6" /><path d="M18 6v12" /></>,
    spark: <><path d="M12 3v3M12 18v3M3 12h3M18 12h3M5.6 5.6l2.1 2.1m8.6 8.6 2.1 2.1m0-12.8-2.1 2.1m-8.6 8.6-2.1 2.1" /><circle cx="12" cy="12" r="3" /></>,
  };
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{paths[name]}</svg>;
}

export default function Home() {
  const [map, setMap] = useState(EXAMPLE_MAP);
  const [algorithm, setAlgorithm] = useState<Algorithm>("optimal");
  const [farm, setFarm] = useState<Farm | null>(null);
  const [turns, setTurns] = useState<Turn[]>([]);
  const [step, setStep] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [animateTurn, setAnimateTurn] = useState(false);
  const [speed, setSpeed] = useState(1);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const socket = useRef<WebSocket | null>(null);
  const duration = 900 / speed;

  useEffect(() => () => { socket.current?.close(); }, []);
  useEffect(() => {
    if (!playing) return;
    const timer = window.setTimeout(() => {
      if (step < turns.length) { setAnimateTurn(true); setStep(step + 1); }
      else setPlaying(false);
    }, duration);
    return () => window.clearTimeout(timer);
  }, [playing, step, turns.length, duration]);

  const preview = farm ?? (map === EXAMPLE_MAP ? EXAMPLE_FARM : null);
  const playback = useMemo(() => preview ? indexPlayback(preview, turns) : null, [preview, turns]);
  const arrived = playback?.arrivals[step] ?? 0;

  function clearSimulation() {
    setFarm(null);
    setTurns([]);
    setStep(0);
    setPlaying(false);
    setAnimateTurn(false);
    setError("");
  }

  function changeMap(value: string) {
    setMap(value);
    clearSimulation();
  }

  function changeAlgorithm(value: Algorithm) {
    setAlgorithm(value);
    clearSimulation();
  }

  function runSimulation() {
    setError("");
    setFarm(null);
    setTurns([]);
    setStep(0);
    setPlaying(false);
    setAnimateTurn(false);
    setLoading(true);
    let connection: WebSocket;
    try {
      connection = new WebSocket(WS_URL);
    } catch {
      setLoading(false);
      setError("The WebSocket address is invalid. Check NEXT_PUBLIC_WS_URL.");
      return;
    }
    socket.current = connection;
    let initial: Farm | null = null;
    const received: Turn[] = [];
    let finished = false;
    connection.onopen = () => connection.send(JSON.stringify({ map, algorithm }));
    connection.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data) as ServerEvent;
        if (message.type === "initial") initial = message;
        else if (message.type === "turn") received.push(message);
        else if (message.type === "error") {
          finished = true;
          setError(message.message);
          setLoading(false);
          connection.close();
        } else if (message.type === "complete") {
          if (!initial) throw new Error("Missing map");
          finished = true;
          setFarm(initial);
          setTurns(received);
          setLoading(false);
          setPlaying(received.length > 0);
          connection.close();
        }
      } catch {
        finished = true;
        setError("The server sent an invalid response. Please try again.");
        setLoading(false);
        connection.close();
      }
    };
    connection.onerror = () => {
      if (!finished) setError("Could not connect to the simulation server. Make sure the backend is running.");
    };
    connection.onclose = () => {
      if (!finished) {
        setLoading(false);
        setError("The connection closed before the simulation completed. Check that the backend is running and try again.");
      }
      if (socket.current === connection) socket.current = null;
    };
  }

  function togglePlayback() {
    if (step >= turns.length) setStep(0);
    if (playing) setAnimateTurn(false);
    setPlaying(!playing);
  }

  const progress = turns.length ? (step / turns.length) * 100 : 0;
  const status = loading ? "Finding paths" : playing ? "Simulation running" : farm && step === turns.length ? "Simulation complete" : farm ? "Simulation ready" : "Ready to explore";

  return (
    <main className="app-shell">
      <header className="topbar">
        <a className="brand" href="/" aria-label="Lem-in home">
          <span className="brand-mark"><span /><span /><span /></span>
          <span>lem<span className="brand-accent">.</span>in</span>
        </a>
        <span className="topbar-note">A little world in motion</span>
        <div className="header-status"><span className="status-dot" /> {status}</div>
      </header>

      <section className="workspace">
        <div className="workspace-heading">
          <div><div className="heading-kicker"><span /> THE ANT FARM</div><h1>Watch the colony move<span>.</span></h1><p>Give your ants a map, then watch them find their way home.</p></div>
          <div className="heading-decoration" aria-hidden="true"><span /><span /><span /><span /><span /></div>
        </div>

        <div className="workspace-grid">
          <aside className="map-panel">
            <div className="panel-heading"><div className="section-icon"><Icon name="spark" /></div><div><h2>Your map</h2><p>The starting point for your colony</p></div></div>
            <div className="editor-top"><label htmlFor="map-input">Map configuration</label><button className="text-button" type="button" onClick={() => changeMap(EXAMPLE_MAP)} disabled={loading}>Load example</button></div>
            <textarea id="map-input" value={map} onChange={(event) => changeMap(event.target.value)} spellCheck={false} disabled={loading} aria-describedby="map-help" />
            <p id="map-help" className="editor-help">Paste a lem-in map with rooms, coordinates, and links.</p>
            <div className="algorithm-control">
              <label htmlFor="algorithm">Pathfinding algorithm</label>
              <select id="algorithm" value={algorithm} onChange={(event) => changeAlgorithm(event.target.value as Algorithm)} disabled={loading} aria-describedby="algorithm-help">
                <option value="optimal">SPFA</option>
                <option value="bfs">BFS</option>
                <option value="dfs">DFS</option>
              </select>
              <p id="algorithm-help">{ALGORITHM_HELP[algorithm]}</p>
            </div>
            {error && <div className="error-message" role="alert">{error}</div>}
            <button className="run-button" type="button" onClick={runSimulation} disabled={loading || !map.trim()}>
              <Icon name="play" size={16} /> {loading ? "Finding paths..." : "Run simulation"} <span><Icon name="arrow" size={17} /></span>
            </button>
            <div className="map-tip"><span className="tip-icon">✳</span><p><strong>New here?</strong><br />Try the example map to see how the colony finds its way.</p></div>
          </aside>

          <section className="simulation-panel" aria-label="Simulation">
            <div className="simulation-header">
              <div><div className="simulation-title"><h2>Colony view</h2><span className="view-tag">{farm ? "Your map" : preview ? "Example map" : "Awaiting map"}</span></div><p>Follow each ant from start to finish.</p></div>
              <div className="live-indicator"><span /> {playing ? "Playing" : loading ? "Working" : farm ? "Paused" : "Preview"}</div>
            </div>
            <div className="graph-area">
              {preview ? <FarmGraph farm={preview} playback={playback!} turns={turns} step={step} playing={playing && animateTurn} duration={duration} /> : <div className="empty-graph"><span className="empty-symbol">✳</span><strong>Your map will appear here</strong><p>Run the simulation to explore the colony.</p></div>}
              <div className="graph-key"><span><i className="key-start" /> Start</span><span><i className="key-room" /> Room</span><span><i className="key-end" /> End</span><span><i className="key-ant" /> Ant</span></div>
            </div>
            <div className="playback">
              <div className="playback-top"><div><strong>Playback</strong><span>{farm ? `Turn ${step} of ${turns.length}` : "Run your map to begin"}</span></div><div className="speed-control"><label htmlFor="speed">Speed</label><select id="speed" value={speed} onChange={(event) => setSpeed(Number(event.target.value))}><option value="0.5">0.5×</option><option value="1">1×</option><option value="2">2×</option><option value="4">4×</option></select></div></div>
              <input className="timeline" type="range" min="0" max={Math.max(turns.length, 1)} value={step} disabled={!farm || !turns.length} onChange={(event) => { setPlaying(false); setAnimateTurn(false); setStep(Number(event.target.value)); }} aria-label="Simulation turn" style={{ "--progress": `${progress}%` } as React.CSSProperties} />
              <div className="playback-bottom"><span>0</span><div className="controls">
                <button type="button" aria-label="Previous turn" onClick={() => { setPlaying(false); setAnimateTurn(false); setStep(Math.max(0, step - 1)); }} disabled={!farm || step === 0}><Icon name="back" /></button>
                <button className="play-button" type="button" aria-label={playing ? "Pause" : step === turns.length && step > 0 ? "Replay" : "Play"} onClick={togglePlayback} disabled={!farm || !turns.length}><Icon name={playing ? "pause" : "play"} size={18} /></button>
                <button type="button" aria-label="Next turn" onClick={() => { setPlaying(false); setAnimateTurn(false); setStep(Math.min(turns.length, step + 1)); }} disabled={!farm || step >= turns.length}><Icon name="forward" /></button>
                <button type="button" aria-label="Reset playback" onClick={() => { setPlaying(false); setAnimateTurn(false); setStep(0); }} disabled={!farm || step === 0}><Icon name="reset" size={17} /></button>
              </div><span>{turns.length}</span></div>
            </div>
            <div className="stats-row">
              <div><span>Ants in colony</span><strong>{farm?.ants ?? preview?.ants ?? "—"}</strong></div>
              <div><span>Rooms</span><strong>{farm?.rooms.length ?? preview?.rooms.length ?? "—"}</strong></div>
              <div><span>Arrived home</span><strong>{farm ? arrived : "—"}<small>{farm ? ` / ${farm.ants}` : ""}</small></strong></div>
              <div><span>Turns</span><strong>{farm ? turns.length : "—"}</strong></div>
            </div>
          </section>
        </div>
        <footer><span>Made for curious minds and tiny travellers.</span><span>LEM-IN SIMULATOR <b>✳</b></span></footer>
      </section>
    </main>
  );
}
