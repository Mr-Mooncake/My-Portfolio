---
title: "Lem-In"
summary: "A Go program that moves a colony of ants through a maze of rooms in the fewest turns, using a min-cost flow to pick routes that never share a room."
stack: [go, algorithms, graphs]
repo: "https://github.com/Mr-Mooncake/lem-in"
image: "/static/img/projects/lem-in.png"
weight: 2
---

A team project in Go. It reads a map of rooms and tunnels, finds the best set
of routes from start to end that never share a room, spreads the ants across
them, and prints every move turn by turn.

## My part

- The path finding: a min-cost flow with split rooms, so routes can be
  rerouted or undone while searching
- Choosing how many routes to use for the number of ants, and which ant takes
  which route
- The turn-by-turn output, and an audit test suite of 21 tests
