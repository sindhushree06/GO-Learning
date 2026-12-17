package main

import "fmt"

type Node struct {
	Key   int
	Value int
	next  *Node
	prev  *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node
	tail     *Node
}

func Constructor(capacity int) *LRUCache {
	head := &Node{}
	tail := &Node{}

	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}

}

func (l *LRUCache) Get(key int) (int, bool) {
	node, ok := l.cache[key]
	if !ok {
		return -1, false
	}
	l.remove(node)
	l.insert(node)
	return node.Value, true
}

func (l *LRUCache) remove(node *Node) {
	prevNode := node.prev
	nextNode := node.next
	prevNode.next = nextNode
	nextNode.prev = prevNode
}

func (l *LRUCache) insert(node *Node) {
	firstNode := l.head.next
	l.head.next = node
	node.prev = l.head

	node.next = firstNode
	firstNode.prev = node
}

func (l *LRUCache) Put(key int, value int) {
	//check if key exists
	node, ok := l.cache[key]
	if ok {
		l.remove(node)
		node.Value = value
		l.insert(node)
		return
	}
	if len(l.cache) == l.capacity {
		//remove least recently used node
		nodeToRemove := l.tail.prev
		l.remove(nodeToRemove)
		delete(l.cache, nodeToRemove.Key)
	}

	nodeToInsert := &Node{
		Key:   key,
		Value: value,
	}

	l.insert(nodeToInsert)
	l.cache[key] = nodeToInsert

}

func main() {
	cache := Constructor(2)
	cache.Put(1, 1)
	cache.Put(2, 2)

	fmt.Println(cache.Get(1))
	fmt.Println(cache.Get(2))

	cache.Put(3, 3)
	fmt.Println(cache.Get(2))
	fmt.Println(cache.Get(3))

	fmt.Println(cache.Get(1))
}
