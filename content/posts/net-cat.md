---
title: "Net-Cat: building a group chat on raw TCP"
date: 2026-11-11
tags: [project, go, networking]
summary: "A team project that rebuilds NetCat as a 10-person chat room in Go, and what it taught me about goroutines, mutexes and clients that misbehave."
---

NetCat (`nc`) is the Swiss Army knife of networking: it opens a raw TCP
connection and passes whatever you type straight through. Net-Cat is our Go
rebuild of its server mode, turned into a chat room. Start the server, and
anyone can join from a terminal:

```bash
go run . 2525        # the server
nc localhost 2525    # each person who wants to chat
```

No client app, no browser, no protocol beyond "a line of text ends with a
newline". That simplicity is what makes it a good way to learn how a server
really juggles many people at once.

## What a session looks like

Every new connection is greeted with a penguin and asked for a name. After
that, everything typed is stamped with the time and the sender's name and sent
to everyone else:

```text
[ENTER YOUR NAME]: Lee
[2026-12-02 09:11:57][Yaser]:Hello everyone
[2026-12-02 09:11:58][Lee]:hi Yaser
```

The first line Lee sees after picking a name is Yaser's earlier message.
Latecomers get the whole history replayed before their first prompt. The
others see `Lee has joined our chat...`, and later `Lee has left our chat...`.

## The rules we had to meet

- Up to 10 clients at once. The 11th is turned away.
- Empty names and empty messages are rejected.
- One client leaving, crashing or freezing must never affect the others.
- Only the standard library, and shared data must be protected with mutexes
  or channels.

## How it works

### One goroutine per client

The server's main loop does only one thing: accept connections. Each new
connection gets its own goroutine and its own session, so the accept loop is
free again immediately:

```go
for {
	conn, err := listener.Accept()
	// ...
	if !acquireSlot() {
		conn.Write([]byte("Chat is full. Try again later.\n"))
		conn.Close()
		continue
	}
	go func() {
		defer releaseSlot()
		handleClient(conn)
	}()
}
```

The 10-client limit is a counter behind a mutex. `acquireSlot` refuses when it
reaches 10, and the `defer releaseSlot()` hands the slot back however the
session ends: `exit`, Ctrl+C, a dropped connection, or a crash.

### Shared state, three locks

Ten goroutines all touch the same data, so every shared piece has a lock:

- **The list of connected clients** uses a `sync.RWMutex`. Every message
  reads it, but only joins and leaves change it, so readers don't need to
  wait for each other.
- **The chat history** uses a `sync.Mutex`, and its `All()` method returns a
  *copy*. Whoever is replaying history to a new client loops over their own
  slice while new messages keep arriving.
- **Each client's connection** has its own mutex, so two messages being sent
  to the same person at the same moment can't get their bytes mixed together.

### The broken-client problem

This is the part I worked on most. The obvious broadcast is a loop:

```go
for _, c := range clients {
	c.Conn.Write(msg) // ← one frozen client freezes everyone
}
```

If one person's connection stalls, for example their laptop sleeps
mid-chat, `Write` can block, and the message never reaches anyone after them
in the loop. Our broadcast fixes that in three ways:

1. It **copies the client list** and releases the lock before sending, so a
   slow network write never holds up someone joining or leaving.
2. It sends to **each receiver in its own goroutine**, so receivers don't wait
   in line behind each other.
3. Every write has a **2-second deadline**. A stuck connection fails, gets
   closed, and its own session cleans itself up, which tells everyone else the
   person has left.

```go
go func(c *Client) {
	defer wg.Done()
	if err := c.send("\n" + text + "\n" + formatPrompt(c.Name)); err != nil {
		c.Conn.Close() // broken client: close it so its own session ends
	}
}(c)
```

### A session that can't take the server down

Each session ends with `defer` clean-up: remove the client, tell the others,
close the connection. At the top sits a `recover()`, so even a bug that panics
inside one session becomes a log line instead of killing the whole server and
everyone's chat.

## How we worked as a team

Three of us had four days. Before writing any code, we wrote a checklist that
split the project by file, with one owner and one Git branch per person:

- **Server and connections:** the listener, the accept loop and the limit.
- **Client sessions** (me): the welcome screen, names, the chat loop and exits.
- **Messages and broadcast:** formatting, history and sending.

We agreed on function names on day one (`Start`, `handleClient`,
`broadcast`, `sendHistory`), so everyone could code against the others' parts
before they existed. When the join and leave milestone was blocked waiting on
broadcast, I wrote it so we could keep moving, with a note in the file for its
owner.

## What I learned

- How TCP connections behave: reads that block, writes that can stall, and
  `io.EOF` as the normal way a client says goodbye.
- Goroutines are cheap, but **shared state isn't**. Deciding what to lock,
  and for how short a time, is the real work.
- Design for the client that misbehaves, not the one that behaves.
- Agreeing on interfaces first lets a team build in parallel.

The code and a full README are on [GitHub](https://github.com/Mr-Mooncake/net-cat).
