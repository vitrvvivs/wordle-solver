package main

import "strings"

type Word [5]byte

func (w *Word) String() string {
	str := ""
	for _, c := range w {
		str += string(c + 'a')
	}
	return str
}

func NewWord(s string) (w *Word) {
	//lowercase the string
	w = &Word{}
	for j, l := range strings.ToLower(s) {
		w[j] = byte(l) - 'a'
	}
	return
}
