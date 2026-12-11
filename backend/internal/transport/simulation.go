// Package transport adapts simulation requests to the WebSocket protocol.
package transport

import (
	"errors"
	"net/http"

	"lem-in/backend/internal/domin"
	"lem-in/backend/internal/transport/ws"
)

const maxConnections = 32

type simulationRequest struct {
	Map       string `json:"map"`
	Algorithm string `json:"algorithm"`
}

type room struct {
	Name string `json:"name"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

type link struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type move struct {
	Ant  int    `json:"ant"`
	From string `json:"from"`
	To   string `json:"to"`
}

type initialEvent struct {
	Type  string `json:"type"`
	Ants  int    `json:"ants"`
	Start string `json:"start"`
	End   string `json:"end"`
	Rooms []room `json:"rooms"`
	Links []link `json:"links"`
}

type turnEvent struct {
	Type  string `json:"type"`
	Turn  int    `json:"turn"`
	Moves []move `json:"moves"`
}

type completionEvent struct {
	Type  string `json:"type"`
	Turns int    `json:"turns"`
}

type errorEvent struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// NewRouter configures the HTTP routes for the backend.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/ws", NewHandler())
	return mux
}

// NewHandler creates the WebSocket endpoint, with a limit on concurrent clients.
func NewHandler() http.Handler {
	connections := make(chan struct{}, maxConnections)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case connections <- struct{}{}:
			defer func() { <-connections }()
		default:
			http.Error(w, "too many simulations", http.StatusServiceUnavailable)
			return
		}
		conn, err := ws.Upgrade(w, r)
		if err != nil {
			return
		}
		defer conn.Close()

		var request simulationRequest
		if err := conn.ReadJSON(&request); err != nil {
			_ = conn.WriteJSON(errorEvent{Type: "error", Message: "invalid simulation request"})
			return
		}
		simulation, err := domin.PrepareWithAlgorithm(request.Map, request.Algorithm)
		if err != nil {
			_ = conn.WriteJSON(errorEvent{Type: "error", Message: err.Error()})
			return
		}
		if err := conn.WriteJSON(makeInitialEvent(simulation.Map())); err != nil {
			reportOversizedEvent(conn, err)
			return
		}
		turns := 0
		err = simulation.Run(func(turn int, moves []domin.Move) error {
			turns = turn
			event := turnEvent{Type: "turn", Turn: turn, Moves: make([]move, 0, len(moves))}
			for _, m := range moves {
				event.Moves = append(event.Moves, move{Ant: m.Ant, From: m.From, To: m.To})
			}
			return conn.WriteJSON(event)
		})
		if err != nil {
			reportOversizedEvent(conn, err)
			return
		}
		_ = conn.WriteJSON(completionEvent{Type: "complete", Turns: turns})
	})
}

func makeInitialEvent(colony domin.Map) initialEvent {
	event := initialEvent{
		Type:  "initial",
		Ants:  colony.Ants,
		Start: colony.Start,
		End:   colony.End,
		Rooms: make([]room, 0, len(colony.Rooms)),
		Links: make([]link, 0, len(colony.Links)),
	}
	for _, r := range colony.Rooms {
		event.Rooms = append(event.Rooms, room{Name: r.Name, X: r.X, Y: r.Y})
	}
	for _, l := range colony.Links {
		event.Links = append(event.Links, link{From: l.From, To: l.To})
	}
	return event
}

// reportOversizedEvent reports encoding limits while the connection is still usable.
func reportOversizedEvent(conn *ws.Conn, err error) {
	if errors.Is(err, ws.ErrMessageTooLarge) {
		_ = conn.WriteJSON(errorEvent{Type: "error", Message: "simulation event exceeds the WebSocket message limit"})
	}
}
