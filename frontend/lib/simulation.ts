export type Room = { name: string; x: number; y: number };
export type Link = { from: string; to: string };
export type Move = { ant: number; from: string; to: string };
export type Farm = { type: "initial"; ants: number; start: string; end: string; rooms: Room[]; links: Link[] };
export type Turn = { type: "turn"; turn: number; moves: Move[] };
export type ServerEvent = Farm | Turn | { type: "complete"; turns: number } | { type: "error"; message: string };
export type Algorithm = "optimal" | "bfs" | "dfs";

export const EXAMPLE_MAP = `10
##start
start 0 3
##end
end 10 3
A 2 1
B 4 1
C 6 1
D 8 1
E 3 3
F 7 3
G 2 5
H 5 5
I 8 5
start-A
A-B
B-C
C-D
D-end
start-E
E-F
F-end
start-G
G-H
H-I
I-end`;

export const EXAMPLE_FARM: Farm = {
  type: "initial", ants: 10, start: "start", end: "end",
  rooms: [
    { name: "start", x: 0, y: 3 }, { name: "end", x: 10, y: 3 },
    { name: "A", x: 2, y: 1 }, { name: "B", x: 4, y: 1 },
    { name: "C", x: 6, y: 1 }, { name: "D", x: 8, y: 1 },
    { name: "E", x: 3, y: 3 }, { name: "F", x: 7, y: 3 },
    { name: "G", x: 2, y: 5 }, { name: "H", x: 5, y: 5 }, { name: "I", x: 8, y: 5 },
  ],
  links: [
    ["start", "A"], ["A", "B"], ["B", "C"], ["C", "D"], ["D", "end"],
    ["start", "E"], ["E", "F"], ["F", "end"],
    ["start", "G"], ["G", "H"], ["H", "I"], ["I", "end"],
  ].map(([from, to]) => ({ from, to })),
};
