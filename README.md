# 🐜 Lem-in (Go)

A graph algorithm project written in Go that computes the optimal paths to efficiently move ants from a start room to an end room with the minimum number of turns.

---

## 🚀 Overview

**Lem-in** simulates an ant colony navigating through a network of rooms and tunnels.
The goal is to move all ants from the **start** to the **end** using the **best combination of disjoint shortest paths**, minimizing total turns.

---

## ✨ Features

* 🧠 Advanced graph algorithms (flow + shortest paths)
* 🔀 Finds **multiple disjoint paths**
* ⚡ Optimizes **number of turns**
* 📥 Robust input parsing with validation
* ❌ Handles invalid input gracefully
* 🐜 Real-time simulation of ants movement

---

## 🧠 Algorithm

This project is based on:

* **Residual Graphs**
* **Vertex Splitting**
* **Successive Shortest Path (SPFA)**
* **Flow Augmentation**
* **Turn Optimization using Binary Search**

---

## 📂 Project Structure

```txt id="skf72m"
lem-in/
├── main.go
├── Dependencies/
│   ├── parser.go
│   ├── graph.go
│   ├── paths.go
│   ├── simulation.go
│   └── error.go
```

---

## 🛠️ Usage

```bash id="9s6d3c"
go run . <filename>
```

---

## 📌 Example

### Input:

```txt id="3a2k1f"
4
##start
start 0 0
##end
end 1 1
start-a
a-end
```

### Output:

```txt id="p3m9dk"
L1-a L2-a
L1-end L2-end L3-a L4-a
...
```

---

## ⚠️ Error Handling

The program validates:

* Invalid number of ants
* Missing start/end
* Duplicate rooms or links
* Invalid format
* No valid path

Example:

```txt id="k2d9fa"
ERROR: invalid data format
```

---

## 🐜 Simulation

* Ants are distributed optimally across paths
* Movement is printed step-by-step:

```txt id="h1z9qm"
L1-room L2-room L3-room
```

---

## 🎯 Learning Objectives

* Graph theory & algorithms
* Network flow concepts
* Pathfinding optimization
* Parsing and validation
* Algorithmic problem solving in Go

---

## ⚙️ Requirements

* Go (Golang)
* Standard library only

---

## 👤 Author

Mohammed Amine El Bouziani
📍 Oujda, Morocco
💼 GitHub: https://github.com/elbouziani-codes

---

## 📄 License

This project is part of the Zone01 Oujda curriculum.
