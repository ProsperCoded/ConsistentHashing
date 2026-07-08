package main

import (
	"fmt"
	"hash/crc32"
	"math/rand"
	"strconv"
)

type Node struct {
	id       string
	position int
	shard    *Shard
}

type Shard struct {
	shardID int
	ch      chan payload
	output  chan response
	data    map[int]data
	name    string
	nodes   []*Node
}

func listen(s *Shard) {
	for p := range s.ch {
		switch p.action {
		case find:
			d, ok := s.data[p.data.position]
			s.output <- response{data: d, ok: ok}
		case add:
			s.data[p.data.position] = p.data
			s.output <- response{data: p.data, ok: true}
		case remove:
			delete(s.data, p.data.position)
			s.output <- response{data: nil, ok: true}
		case update:
			s.data[p.data.position] = p.data
			s.output <- response{data: p.data, ok: true}
		}
	}
}

func NewShard(id int, name string, b *Bouncer) *Shard {
	s := &Shard{
		shardID: id,
		ch:      make(chan payload),
		output:  make(chan response),
		data:    make(map[int]data),
		name:    name,
	}
	s.nodes = make([]*Node, virtualNodesPerShard)
	for i := 0; i < virtualNodesPerShard; {
		// introduce more entropy for even distribution
		vNodeKey := fmt.Sprintf("%s:%d", strconv.Itoa(s.shardID), rand.Intn(10000))
		id := fmt.Sprintf("%d-%d", i, s.shardID)
		s.nodes[i] = &Node{id: id, position: hash(vNodeKey), shard: s}
		b.allNodes.Insert(s.nodes[i])
		i += 1
	}
	go listen(s)

	return s
}

func hash(key string) int {
	return int(crc32.ChecksumIEEE([]byte(key))) % ringSize
}

type Bouncer struct {
	shards   []*Shard
	allNodes BST
}

func (b *Bouncer) addShard(name string) int {
	s := NewShard(len(b.shards), name, b)
	b.shards = append(b.shards, s)
	return s.shardID
}

func (b *Bouncer) removeShard(name string) {
	if len(b.shards) == 0 {
		return
	}
	b.shards = b.shards[:len(b.shards)-1]
}

func (b *Bouncer) addItem(item string) (int, bool) {
	position := hash(item)
	nearestNode := b.allNodes.findNearestNode(position)
	if nearestNode == nil {
		return 0, false
	}
	nearestNode.shard.ch <- payload{action: add, data: data{value: item, position: position}}
	result := <-nearestNode.shard.output
	return result.data.(data).position, result.ok
}
func (b *Bouncer) getItem(position string) (data, bool) {
	positionInt := convertToInt(position)
	nearestNode := b.allNodes.findNearestNode(positionInt)
	if nearestNode == nil {
		return data{}, false
	}
	nearestNode.shard.ch <- payload{action: find, data: data{position: positionInt}}
	result := <-nearestNode.shard.output
	if !result.ok {
		return data{}, false
	}
	if d, ok := result.data.(data); ok {
		return d, true
	}
	return data{}, false
}

func (b *Bouncer) removeItem(position string) bool {

	positionInt := convertToInt(position)
	nearestNode := b.allNodes.findNearestNode(positionInt)
	if nearestNode == nil {
		return false
	}
	nearestNode.shard.ch <- payload{action: remove, data: data{position: positionInt}}
	result := <-nearestNode.shard.output
	return result.ok
}

func (b *Bouncer) updateItem(position string, item string) bool {
	positionInt := convertToInt(position)
	nearestNode := b.allNodes.findNearestNode(positionInt)
	if nearestNode == nil {
		return false
	}
	nearestNode.shard.ch <- payload{action: update, data: data{value: item, position: positionInt}}
	result := <-nearestNode.shard.output
	return result.ok
}

func main() {
	fmt.Println(
		`
		------------------ Consistent Hashing Simulation ------------------  -
		enter - spun to spin up a new shard (shard) \
		enter - despun a shard (shard) \
		enter - add an item (item) \
		enter - get an item (item) \
		enter - update an item (item) \
		enter - remove an item (item) \
		enter - exit (exit) \
		`)
	b := &Bouncer{
		allNodes: BST{root: nil},
		shards:   []*Shard{},
	}
	for {
		fmt.Print("enter command: ")
		var command string
		fmt.Scanln(&command)
		switch command {

		case "spun":
			fmt.Print("enter shard name: ")
			var shardName string
			fmt.Scanln(&shardName)
			shardID := b.addShard(shardName)
			fmt.Printf("✓ Shard '%s' created with ID %d\n", shardName, shardID)

		case "despun":
			fmt.Print("enter shard name: ")
			var shardName string
			fmt.Scanln(&shardName)
			b.removeShard(shardName)
			fmt.Printf("✓ Shard '%s' removed\n", shardName)

		case "add":
			fmt.Print("enter item: ")
			var item string
			fmt.Scanln(&item)
			position, ok := b.addItem(item)
			if ok {
				fmt.Printf("✓ Item '%s' added at position %d\n", item, position)
			} else {
				fmt.Println("✗ Failed to add item")
			}
		case "get":
			fmt.Print("enter position: ")
			var position string
			fmt.Scanln(&position)
			d, ok := b.getItem(position)
			if ok {
				fmt.Printf("✓ Found: %s at position %d\n", d.value, d.position)
			} else {
				fmt.Println("✗ Item not found")
			}
		case "update":
			fmt.Print("enter position: ")
			var position string
			fmt.Scanln(&position)
			fmt.Print("enter new value: ")
			var newValue string
			fmt.Scanln(&newValue)
			ok := b.updateItem(position, newValue)
			if ok {
				fmt.Printf("✓ Item at position %s updated to '%s'\n", position, newValue)
			} else {
				fmt.Println("✗ Failed to update item")
			}
		case "remove":
			fmt.Print("enter position: ")
			var position string
			fmt.Scanln(&position)
			ok := b.removeItem(position)
			if ok {
				fmt.Printf("✓ Item at position %s removed\n", position)
			} else {
				fmt.Println("✗ Failed to remove item")
			}
		case "exit":
			return
		}
	}
}
