package list

import (
	"fmt"
	"strconv"
)

type Node struct {
	data int
	next *Node
	prev *Node
}

type List struct {
	head    *Node
	tail    *Node
	counter int
}

// index goes from 0
func (l *List) Move(index int) (n1 *Node) {
	k := 0
	n := l.head
	for k < index {
		n = n.next
		k++
	}
	return n

}

func (l *List) AddToEnd(d int) {
	n := &Node{data: d}
	if l.counter == 0 {
		l.head = n
		l.tail = n
	} else {
		n.prev = l.tail
		l.tail.next = n
		l.tail = n
	}
	l.counter++
}

func (l *List) AddInFrstPos(d int) {
	n := &Node{data: d}
	if l.head == nil {
		l.head = n
		l.tail = n
	} else {
		n.next = l.head
		l.head.prev = n
		l.head = n
	}
	l.counter++
}

func (l *List) AddInPos(d int, index int) {
	np := l.Move(index - 1)
	nc := l.Move(index)
	n := &Node{data: d}
	n.next = nc
	n.prev = np
	np.next = n
	nc.prev = n
	l.counter++
}

func (l *List) DelFrst() {
	l.head = l.head.next
	if l.head != nil {
		l.head.prev = nil
	} else {
		l.tail = nil
	}
	l.counter--
}

func (l *List) DelInPos(index int) {
	n := l.Move(index)
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		l.head = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		l.tail = n.prev
	}
	l.counter--
}

func (l *List) DelLast() {
	if l.tail == nil {
		return
	}
	if l.tail.prev != nil {
		l.tail = l.tail.prev
		l.tail.next = nil
	} else {
		l.head = nil
		l.tail = nil
	}
	l.counter--
}

func (l *List) StringFromHead() string {
	s := ""
	n := l.head
	for n != nil {
		s += strconv.Itoa(n.data)
		n = n.next
	}
	return s
}

func (l *List) PrintFromHead() {
	fmt.Print("From head: ")
	n := l.head
	for n != nil {
		fmt.Print(n.data, " ")
		n = n.next
	}
	fmt.Println()
}

func (l *List) PrintFromTail() {
	fmt.Print("From tail: ")
	n := l.tail
	for n != nil {
		fmt.Print(n.data, " ")
		n = n.prev
	}
	fmt.Println()
}
