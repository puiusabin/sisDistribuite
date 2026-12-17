package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

type State int

const (
	Susceptible State = iota
	Infected
)

type Message struct {
	From int
}

type Phase int

const (
	PhasePush Phase = iota
	PhaseReceive
)

type Node struct {
	id        int
	state     State
	neighbors []int
	inbox     chan Message
	ctrl      chan Phase
}

// Run is the node's goroutine. The coordinator drives it through the two
// phases of every synchronous round and the node reports back on done.
//
// PhasePush:    an infected node pushes to one random neighbor, reports 1 if it sent.
// PhaseReceive: the node drains its inbox, reports 1 if it is infected afterwards.
func (node *Node) Run(inboxes []chan Message, done chan<- int) {
	for phase := range node.ctrl {
		switch phase {
		case PhasePush:
			sent := 0
			if node.state == Infected && len(node.neighbors) > 0 {
				j := node.neighbors[rand.Intn(len(node.neighbors))]
				inboxes[j] <- Message{From: node.id}
				sent = 1
			}
			done <- sent
		case PhaseReceive:
			for len(node.inbox) > 0 {
				<-node.inbox
				node.state = Infected
			}
			infected := 0
			if node.state == Infected {
				infected = 1
			}
			done <- infected
		}
	}
}

func allReachable(adj [][]int, s int) bool {
	seen := make([]bool, len(adj))
	seen[s] = true
	queue := []int{s}
	count := 1
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if !seen[v] {
				seen[v] = true
				count++
				queue = append(queue, v)
			}
		}
	}
	return count == len(adj)
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var n, m, s int
	fmt.Fscan(in, &n, &m, &s)

	adj := make([][]int, n)
	for range m {
		var u, v int
		fmt.Fscan(in, &u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	if !allReachable(adj, s) {
		fmt.Println("Graful nu este conex: nu toate nodurile pot fi infectate")
		return
	}

	// Each node receives at most one push per infected node per round.
	inboxes := make([]chan Message, n)
	nodes := make([]*Node, n)
	for i := range n {
		inboxes[i] = make(chan Message, n)
		nodes[i] = &Node{
			id:        i,
			state:     Susceptible,
			neighbors: adj[i],
			inbox:     inboxes[i],
			ctrl:      make(chan Phase),
		}
	}
	nodes[s].state = Infected

	done := make(chan int, n)
	for _, node := range nodes {
		go node.Run(inboxes, done)
	}

	broadcast := func(phase Phase) int {
		for _, node := range nodes {
			node.ctrl <- phase
		}
		total := 0
		for range n {
			total += <-done
		}
		return total
	}

	rounds, messages, infected := 0, 0, 1
	for infected < n {
		rounds++
		messages += broadcast(PhasePush)
		infected = broadcast(PhaseReceive)
	}

	for _, node := range nodes {
		close(node.ctrl)
	}

	fmt.Println(rounds)
	fmt.Println(messages)
}
