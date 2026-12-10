package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Message struct {
	Type     string
	Pos      int
	Char     rune
	ClientID int
}

type Client struct {
	doc    []rune
	buffer []Message
	inbox  chan Message
}

type Server struct {
	doc   []rune
	inbox chan Message
}

func IT(o1 Message, o2 Message) Message {
	if o1.Type == "noop" || o2.Type == "noop" {
		return o1
	}

	if o1.Type == "ins" && o2.Type == "ins" {
		if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ClientID < o1.ClientID) {
			o1.Pos++
		}
	} else if o1.Type == "ins" && o2.Type == "del" {
		if o2.Pos < o1.Pos {
			o1.Pos--
		}
	} else if o1.Type == "del" && o2.Type == "ins" {
		if o2.Pos <= o1.Pos {
			o1.Pos++
		}
	} else {
		if o2.Pos < o1.Pos {
			o1.Pos--
		} else if o2.Pos == o1.Pos {
			o1.Type = "noop"
		}
	}
	return o1
}

func Apply(doc []rune, op Message) []rune {
	if op.Type == "ins" {
		return slices.Insert(doc, op.Pos, op.Char)
	}
	if op.Type == "del" {
		return slices.Delete(doc, op.Pos, op.Pos+1)
	}
	return doc
}

func (c *Client) Local(op Message) {
	c.doc = Apply(c.doc, op)
	c.buffer = append(c.buffer, op)
}

func (c *Client) Receive() {
	op := <-c.inbox
	newBuffer := []Message{}
	for _, l := range c.buffer {
		newBuffer = append(newBuffer, IT(l, op))
		op = IT(op, l)
	}
	c.buffer = newBuffer
	c.doc = Apply(c.doc, op)
}

func (s *Server) Receive(clients []Client) {
	op := <-s.inbox
	s.doc = Apply(s.doc, op)
	for i := range clients {
		if i != op.ClientID {
			clients[i].inbox <- op
		}
	}
}

func Sync(clients []Client, server *Server) {
	for i := range clients {
		for _, op := range clients[i].buffer {
			server.inbox <- op
			server.Receive(clients)
			for j := range clients {
				if j != i {
					clients[j].Receive()
				}
			}
		}
		clients[i].buffer = []Message{}
	}
}

func toInt(text string) int {
	num, err := strconv.Atoi(text)
	if err != nil {
		panic(err)
	}
	return num
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	line := strings.Fields(scanner.Text())
	n := toInt(line[0])
	m := toInt(line[1])

	server := Server{inbox: make(chan Message, 1)}
	clients := make([]Client, n)
	for i := 0; i < n; i++ {
		clients[i] = Client{inbox: make(chan Message, 1)}
	}

	for k := 0; k < m; k++ {
		scanner.Scan()
		line = strings.SplitN(scanner.Text(), " ", 4)

		switch line[0] {
		case "INS":
			id := toInt(line[1])
			char := []rune(line[3])[0]
			clients[id].Local(Message{Type: "ins", Pos: toInt(line[2]), Char: char, ClientID: id})
		case "DEL":
			id := toInt(line[1])
			clients[id].Local(Message{Type: "del", Pos: toInt(line[2]), ClientID: id})
		case "READ":
			id := toInt(line[1])
			fmt.Println("\"" + string(clients[id].doc) + "\"")
		case "SYNC":
			Sync(clients, &server)
		}
	}
}
