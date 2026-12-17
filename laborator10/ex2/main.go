package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
)

const epsilon = 1e-4

type MessageType int

const (
	Start MessageType = iota // coordinator -> i: start an exchange with Peer
	Push                     // i -> j: carries x_i
	Pull                     // j -> i: carries x_j
)

type Message struct {
	Type  MessageType
	From  int
	Peer  int
	Value float64
}

type Result struct {
	ID    int
	Value float64
}

type Node struct {
	id    int
	value float64
	inbox chan Message
}

// Run handles one Push-Pull exchange at a time:
// i pushes x_i to j, j answers with x_j and both set their value to the average.
func (node *Node) Run(inboxes []chan Message, done chan<- struct{}, results chan<- Result) {
	for msg := range node.inbox {
		switch msg.Type {
		case Start:
			inboxes[msg.Peer] <- Message{Type: Push, From: node.id, Value: node.value}
		case Push:
			inboxes[msg.From] <- Message{Type: Pull, From: node.id, Value: node.value}
			node.value = (node.value + msg.Value) / 2
		case Pull:
			node.value = (node.value + msg.Value) / 2
			done <- struct{}{}
		}
	}
	results <- Result{ID: node.id, Value: node.value}
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var n, m, k int
	fmt.Fscan(in, &n, &m, &k)

	inboxes := make([]chan Message, n)
	nodes := make([]*Node, n)
	for i := range n {
		// Buffer of 1 lets a self-loop edge (u, u) push into its own inbox.
		inboxes[i] = make(chan Message, 1)
		nodes[i] = &Node{id: i, inbox: inboxes[i]}
		fmt.Fscan(in, &nodes[i].value)
	}

	edges := make([][2]int, m)
	for e := range m {
		fmt.Fscan(in, &edges[e][0], &edges[e][1])
	}

	done := make(chan struct{})
	results := make(chan Result, n)
	for _, node := range nodes {
		go node.Run(inboxes, done, results)
	}

	if m > 0 {
		for range k {
			edge := edges[rand.Intn(m)]
			inboxes[edge[0]] <- Message{Type: Start, Peer: edge[1]}
			<-done
		}
	}

	for _, inbox := range inboxes {
		close(inbox)
	}

	values := make([]float64, n)
	for range n {
		r := <-results
		values[r.ID] = r.Value
	}

	lo, hi, sum := math.Inf(1), math.Inf(-1), 0.0
	for _, v := range values {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
		sum += v
	}

	if hi-lo < epsilon {
		fmt.Printf("Consens: %.4f\n", sum/float64(n))
		return
	}

	out := make([]string, n)
	for i, v := range values {
		out[i] = fmt.Sprintf("%.4f", v)
	}
	fmt.Println(strings.Join(out, " "))
}
