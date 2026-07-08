package main

import (
	"fmt"
	"math"
	"strconv"
)

type Actions int

var ringSize int = int(math.Pow(2, 32))

const virtualNodesPerShard = 3

type data struct {
	value    string
	position int
}

type payload struct {
	action Actions
	data   data
}

type response struct {
	data any
	ok   bool
}

const (
	find Actions = iota
	add
	remove
	update
)

func convertToInt(position string) int {
	result, err := strconv.Atoi(position)
	if err != nil {
		fmt.Println("Invalid input, type must be an integer")
		panic(err)
	}
	return result
}
