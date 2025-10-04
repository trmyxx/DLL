package list

import "testing"

func TestAdd(t *testing.T) {
	var l List
	l.AddInFrstPos(30)
	l.AddInFrstPos(20)
	l.AddInFrstPos(10)
	result := l.StringFromHead()
	expected := "102030"

	if result != expected {
		t.Errorf("Expected %s, but got %s", expected, result)
	}
}

func TestDel(t *testing.T) {
	var l List
	l.AddInFrstPos(30)
	l.AddInFrstPos(20)
	l.AddInFrstPos(10)
	l.DelInPos(1)
	result := l.StringFromHead()
	expected := "1030"

	if result != expected {
		t.Errorf("Expected %s, but got %s", expected, result)
	}
}
