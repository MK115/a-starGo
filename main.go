package main

import (
	"container/heap"
	"math"
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// --- Grundtypen ---

type Vec2 struct {
	X, Y int
}

type Tile struct {
	Walkable bool
}

type GameMap struct {
	Width, Height int
	Tiles         [][]Tile
}

type Entity struct {
	Pos Vec2
}

// --- Karte erstellen ---

func NewMap(w, h int) *GameMap {
	m := &GameMap{Width: w, Height: h, Tiles: make([][]Tile, h)}
	for y := 0; y < h; y++ {
		m.Tiles[y] = make([]Tile, w)
		for x := 0; x < w; x++ {
			m.Tiles[y][x] = Tile{Walkable: true}
		}
	}
	// zufällige Hindernisse
	for i := 0; i < w*h/6; i++ {
		x, y := rand.Intn(w), rand.Intn(h)
		m.Tiles[y][x].Walkable = false
	}
	return m
}

func (m *GameMap) WalkableAt(v Vec2) bool {
	if v.X < 0 || v.Y < 0 || v.X >= m.Width || v.Y >= m.Height {
		return false
	}
	return m.Tiles[v.Y][v.X].Walkable
}

// --- A*-Pfadfindung ---

type Node struct {
	Pos       Vec2
	G, H, F   float64
	Parent    *Node
	openIndex int
}

type PriorityQueue []*Node

func (pq PriorityQueue) Len() int            { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool  { return pq[i].F < pq[j].F }
func (pq PriorityQueue) Swap(i, j int)       { pq[i], pq[j] = pq[j], pq[i] }
func (pq *PriorityQueue) Push(x interface{}) { *pq = append(*pq, x.(*Node)) }
func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	x := old[n-1]
	*pq = old[:n-1]
	return x
}

func heuristic(a, b Vec2) float64 {
	return math.Abs(float64(a.X-b.X)) + math.Abs(float64(a.Y-b.Y))
}

func AStar(m *GameMap, start, goal Vec2) []Vec2 {
	open := &PriorityQueue{}
	heap.Init(open)

	startNode := &Node{Pos: start}
	heap.Push(open, startNode)

	closed := make(map[Vec2]bool)

	for open.Len() > 0 {
		current := heap.Pop(open).(*Node)
		if current.Pos == goal {
			var path []Vec2
			for n := current; n != nil; n = n.Parent {
				path = append([]Vec2{n.Pos}, path...)
			}
			if len(path) > 1 {
				return path[1:] // ersten Schritt überspringen
			}
			return nil
		}

		closed[current.Pos] = true

		dirs := []Vec2{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		for _, d := range dirs {
			next := Vec2{current.Pos.X + d.X, current.Pos.Y + d.Y}
			if !m.WalkableAt(next) || closed[next] {
				continue
			}

			g := current.G + 1
			h := heuristic(next, goal)
			node := &Node{Pos: next, G: g, H: h, F: g + h, Parent: current}
			heap.Push(open, node)
		}
	}
	return nil
}

// --- Hauptlogik ---

func main() {
	const (
		tileSize = 24
		width    = 20
		height   = 15
	)
	frameCounter := 0
	rand.Seed(time.Now().UnixNano())
	rl.InitWindow(int32(width*tileSize), int32(height*tileSize), "Go A* Pathfinding")
	defer rl.CloseWindow()
	rl.SetTargetFPS(10)

	gameMap := NewMap(width, height)
	player := Entity{Pos: Vec2{X: 2, Y: 2}}
	monster := Entity{Pos: Vec2{X: width - 3, Y: height - 3}}

	for !rl.WindowShouldClose() {
		frameCounter++
		// --- Eingabe Spieler ---
		move := Vec2{}
		if rl.IsKeyPressed(rl.KeyUp) {
			move.Y = -1
		} else if rl.IsKeyPressed(rl.KeyDown) {
			move.Y = 1
		} else if rl.IsKeyPressed(rl.KeyLeft) {
			move.X = -1
		} else if rl.IsKeyPressed(rl.KeyRight) {
			move.X = 1
		}
		newPos := Vec2{player.Pos.X + move.X, player.Pos.Y + move.Y}
		if gameMap.WalkableAt(newPos) {
			player.Pos = newPos
		}

		// --- Monsterpfad berechnen ---
		if frameCounter%10 == 0 {
			path := AStar(gameMap, monster.Pos, player.Pos)
			if len(path) > 0 {
				monster.Pos = path[0]
			}
		}

		// --- Rendering ---
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				col := rl.DarkGray
				if gameMap.Tiles[y][x].Walkable {
					col = rl.LightGray
				}
				rl.DrawRectangle(int32(x*tileSize), int32(y*tileSize), tileSize-1, tileSize-1, col)
			}
		}

		// Spieler
		rl.DrawRectangle(int32(player.Pos.X*tileSize), int32(player.Pos.Y*tileSize), tileSize-2, tileSize-2, rl.Green)

		// Monster
		rl.DrawRectangle(int32(monster.Pos.X*tileSize), int32(monster.Pos.Y*tileSize), tileSize-2, tileSize-2, rl.Red)

		rl.EndDrawing()
	}
}
