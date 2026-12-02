---
title: "Lem-In: how the ants find their way"
date: 2026-11-11
tags: [project, go, algorithms]
summary: "Why the shortest path isn't the answer, and how a min-cost flow with split rooms finds the routes that get every ant home in the fewest turns."
---

Lem-In is a puzzle disguised as an ant farm. You get a map of rooms joined by
tunnels, a `##start` room full of ants, and an `##end` room. Your program must
move every ant to the end in as few turns as possible, under three rules:

- Each turn, an ant may move once, through one tunnel.
- A room holds **one ant at a time**. Only start and end can hold any number.
- You're scored on **turns**, counted until the last ant arrives.

The output is one line per turn, listing every move as `L<ant>-<room>`:

```text
L1-3 L3-2
L1-4 L2-3 L3-5
L1-0 L2-4 L3-6
L2-0 L3-0
```

Three ants, four turns. This post is about how the program decides those moves.
I wrote the path finding, the output and the test suite. My teammates built
the file reading and validation.

## First, how to count turns

Everything rests on one small formula. Take a route that needs **L** moves
from start to end, and send **k** ants down it one behind the other:

- The first ant arrives on turn **L**.
- Each ant behind it is one step back, so it arrives one turn later.
- The last of the **k** ants arrives on turn **L + k − 1**.

```text
route: start → a → b → end   (L = 3 moves), 3 ants

turn 1:  L1-a
turn 2:  L1-b  L2-a
turn 3:  L1-end L2-b  L3-a
turn 4:         L2-end L3-b
turn 5:                L3-end        ← 3 + 3 − 1 = 5 turns
```

With several routes running side by side, the total is whichever route
finishes last. Every decision below tries to make that number as small as
possible.

## Why the shortest path isn't enough

**Idea 1: send everyone down the shortest route.** Fine for a few ants, but
the `k` in `L + k − 1` grows with every ant. A hundred ants on one route means
waiting at least a hundred turns.

**Idea 2: find the shortest route, block its rooms, find the next shortest,
and repeat.** This gives several routes, but the first choice can ruin the
rest. Here's the map I use to test exactly that:

```text
          a ──── d ──── x
        ╱   ╲             ╲
  start       ╲             end
        ╲       ╲         ╱
          c ── y ── b ───
```

The shortest route is `start → a → b → end`, 3 moves. Take it and block its
rooms, and nothing else fits: every other route needs `a` or `b`.

But there are two routes of 4 moves that share no rooms:

- `start → a → d → x → end`
- `start → c → y → b → end`

With 4 ants, one short route takes 3 + 4 − 1 = **6** turns. Two long routes
with 2 ants each take 4 + 2 − 1 = **5**. The greedy approach can never find
that, because it never takes its first choice back.

So we need something that can change its mind.

## The idea: treat the farm as pipes

Flow networks are the classic tool for "how much can get through this system
at once". Picture each tunnel as a pipe that carries one ant-route, and ask:
what's the most routes I can push from start to end, and which ones are the
cheapest?

Three tricks turn the farm into a network that answers that.

### Trick 1: split every room in two

The rule is "one ant per room", but pipes limit *tunnels*, not *rooms*. Two
routes could still cross the same room through different tunnels. The fix is
to split every room into an **in** half and an **out** half, joined by a single
edge of capacity 1:

```text
 before:        ──► b ──►

 after:         ──► b_in ──(capacity 1)──► b_out ──►
```

Every tunnel into `b` now enters `b_in`, and every tunnel out leaves from
`b_out`. Since only one unit can cross the middle edge, at most one route can
use room `b`. Start and end aren't split, because they can hold any number of
ants.

### Trick 2: give every tunnel a cost

Each tunnel edge gets **cost 1**, one turn of walking, and the edge inside a
room gets cost 0. The cost of a route is now its number of moves, and the
total cost of a set of routes is the sum of their lengths.

```go
// every room is split in (2i) and out (2i+1) with capacity 1
for i, name := range names {
	if name != start && name != end {
		add(net, 2*i, 2*i+1, 1, 0) // through the room: capacity 1, cost 0
	}
	for _, nb := range graph[name] {
		add(net, 2*i+1, 2*index[nb], 1, 1) // tunnel: capacity 1, cost 1
	}
}
```

### Trick 3: every edge gets an undo button

Each time `add` creates an edge, it also creates a **reverse edge** with
capacity 0 and the opposite cost:

```go
func add(n *FlowNet, from, to, cap, cost int) {
	n.Adj[from] = append(n.Adj[from], len(n.Edges))
	n.Edges = append(n.Edges, Edge{To: to, Cap: cap, Cost: cost})
	n.Adj[to] = append(n.Adj[to], len(n.Edges))
	n.Edges = append(n.Edges, Edge{To: from, Cap: 0, Cost: -cost})
}
```

When a route uses an edge, that edge's capacity goes down by 1 and the reverse
edge's capacity goes up by 1. A later search can then travel **backwards**
along a used tunnel. That cancels the step, and earns back its cost, which is
why the reverse cost is negative. This is how the algorithm changes its mind.

The pair sits side by side in the edge list (indexes `2n` and `2n+1`), so
`id ^ 1` flips between an edge and its reverse. That one XOR keeps the
bookkeeping tiny.

## Adding routes one at a time

`FindPaths` repeats one step until no more routes fit: **find the cheapest way
to push one more route from start to end**, then commit to it.

The search, `augment`, works like a breadth-first search with one difference:
because reverse edges have negative costs, a room can get *cheaper* after
we've already visited it. So instead of visiting each room once, it puts a
room back in the queue whenever its cost improves. (This is known as SPFA, a
queue-based Bellman-Ford. Dijkstra's algorithm can't be used directly here,
because it assumes costs never go down.)

```go
for _, id := range n.Adj[u] {
	e := n.Edges[id]
	if e.Cap > 0 && dist[u]+e.Cost < dist[e.To] {
		dist[e.To] = dist[u] + e.Cost
		prev[e.To] = id
		if !inQueue[e.To] {
			inQueue[e.To] = true
			queue = append(queue, e.To)
		}
	}
}
```

When the end is reached, it walks back along `prev` and moves one unit of
capacity from each edge to its reverse.

### Watching it escape the trap

On the map above:

**Round 1.** The cheapest route is the short one, `start → a → b → end`, at
cost 3. Committed.

**Round 2.** The search sets off through `c`, which is still free:

```text
start → c → y → b_in            cost so far: 3
```

`b_in → b_out` is full, because round 1 uses room `b`. But round 1 also used
the tunnel `a → b`, so its reverse edge `b_in → a_out` is open, at cost **−1**:

```text
start → c → y → b_in ⇢ a_out → d → x → end
  1     1   1     −1        1   1   1      = cost 5
```

Following that reverse edge **cancels** round 1's step from `a` to `b`. Now
look at what's left:

- Round 1's route lost its middle: `start → a`, and `b → end`.
- Round 2 brought `start → c → y → b` and `a → d → x → end`.

Joined together, they form two clean routes that share no room:

```text
start → a → d → x → end
start → c → y → b → end
```

The total cost checks out: 3 + 5 = 8 = 4 + 4.

After each round, `extract` follows the used edges from start to end to read
the current routes back as lists of room names.

## More routes isn't always better

The flow gives the cheapest set of 1 route, then 2, then 3, and so on, but
which of those sets should we use? That depends on the number of ants. Two
long routes beat one short route only once there are enough ants to fill them.

So after every round, `FindPaths` calculates how many turns the current routes
would take *for this number of ants*, and keeps the best set it has seen:

```go
for augment(net, src, sink) {
	paths := extract(net, src, sink, names)
	sort.SliceStable(paths, func(a, b int) bool { return len(paths[a]) < len(paths[b]) })

	if t := turnsNeeded(paths, ants); bestTurns == -1 || t < bestTurns {
		best, bestTurns = paths, t
	}
}
```

On the trap map:

| Ants | 1 short route | 2 long routes | Chosen |
|---|---|---|---|
| 1 | 3 turns | 4 turns | 1 route |
| 2 | 4 turns | 4 turns | 1 route (a tie keeps the first) |
| 3 | 5 turns | 5 turns | 1 route |
| 4 | 6 turns | **5 turns** | 2 routes |

Running the program confirms it: with 3 ants it sends everyone through `a` and
`b`, and with 4 ants it switches to the two long routes and finishes a turn
earlier.

## Which ant takes which route

With the routes chosen, each ant is handed a route **in order**. Ant 1 picks
first, then ant 2, and so on. Each ant takes the route where it would arrive
soonest: the route's length plus the number of ants already queued on it.

```go
for a := range assign {
	best := 0
	for i := range paths {
		if len(paths[i])+load[i] < len(paths[best])+load[best] {
			best = i
		}
	}
	assign[a] = best
	load[best]++
}
```

Here's the example from the top of this post. Its two routes are
`1 → 3 → 4 → 0` (3 moves) and `1 → 2 → 5 → 6 → 0` (4 moves). In the code,
`len` counts rooms, so the scores are 4 and 5:

| Ant | Short route score | Long route score | Takes |
|---|---|---|---|
| 1 | 4 + 0 = **4** | 5 + 0 = 5 | short |
| 2 | 4 + 1 = **5** | 5 + 0 = 5 | short (a tie goes to the shorter route) |
| 3 | 4 + 2 = 6 | 5 + 0 = **5** | long |

Ants 1 and 2 share the short route and ant 3 takes the long one, which is
exactly what the output shows. Ant 2 waits one turn in the start room behind
ant 1, and everyone is home in 4 turns.

## Printing the moves

The last step is a small simulation. Each turn, it goes through the ants in
order. An ant moves to the next room on its route if that room is free (the
end always is), and the room it leaves becomes free again. Going in number
order means the ant at the front of a route always moves before the ones
behind it, so a whole queue shuffles forward in a single turn.

## How well it holds up

The project's audit maps include farms with 100 and 1,000 ants. I turned
every audit question into a Go test, with 21 tests in all: the example maps
and their maximum turn counts, the bad inputs, the big farms, and checks that
no room ever holds two ants and no tunnel is used twice in one turn. Each run
writes a readable pass/fail report.

## What I learned

- **Greedy is a trap when choices interact.** The best first route and the
  best set of routes are different questions.
- **Reshape the problem until a known algorithm fits.** Splitting rooms turned
  "one ant per room" into "one unit per edge", which flow algorithms already
  handle.
- **Reverse edges are an undo button.** An algorithm that can cancel its own
  past steps can find answers a greedy one never will.
- **Measure what you're scored on.** The flow minimizes total route length,
  but the puzzle is scored on turns, so the program checks turns after every
  round instead of trusting the flow's goal.

The code and a full README are on [GitHub](https://github.com/Mr-Mooncake/lem-in).
