package main

type Possibilities struct {
	// Optimized Set
	wordList *WordList
	// index is the index of the word in the word list, value is whether that word is a possibility
	has [WORD_LIST_SIZE]bool // 2kB
	// list of the indices of the possible words, in ascending order
	// this could be a slice, but a fixed-size array is slightly faster at this size
	list [WORD_LIST_SIZE]uint16 // 4kB
	length uint16
}

func NewPossibilities(wordList *WordList) (p *Possibilities) {
	return &Possibilities{
		has: [WORD_LIST_SIZE]bool{},
		list: [WORD_LIST_SIZE]uint16{},
		wordList: wordList,
		length: 0,
    }
}


func AllPossibilities(wordList *WordList) (p *Possibilities) {
	p = NewPossibilities(wordList)
	var i uint16
	for i = range WORD_LIST_SIZE {
		p.Append(i)
	}
	return p
}

func (p *Possibilities) Append(i uint16) {
	//if p.length > 0 && p.list[p.length-1] > i {
	//	panic("Appending out of order" + fmt.Sprint(i) + " after " + fmt.Sprint(p.list[p.length]))
	//}
	//if p.length > 0 && p.list[p.length-1] == i {
	//	fmt.Println(p.String())
	//	panic("Appending duplicate index " + fmt.Sprint(i))
	//}
	p.has[i] = true
	p.list[p.length] = i
	p.length += 1
}

func (p *Possibilities) Get(i int) bool {
	return p.has[i]
}

func (p *Possibilities) Intersect(other *Possibilities) (result *Possibilities) {
	result = NewPossibilities(p.wordList)
	return p.IntersectInto(result, other)
}

func (p *Possibilities) IntersectInto(result *Possibilities, other *Possibilities) (*Possibilities) {
	result.has = [WORD_LIST_SIZE]bool{}
	result.list = [WORD_LIST_SIZE]uint16{}
	result.length = 0
	result.wordList = p.wordList
	
	if p.length > other.length {
		p, other = other, p
	}
	var i uint16
	for i = 0; i < p.length; i++ {
		if other.has[p.list[i]] {
			result.Append(p.list[i])
		}
	}
	return result
}

func (p *Possibilities) Contains(word *Word) bool {
	for i := uint16(0); i < p.length; i++ {
		idx := p.list[i]
		if p.wordList.List[idx] == *word {
			return true
		}
	}
	return false
}

func (p *Possibilities) String() string {
	str := ""
	for i, v := range p.has {
		if v {
			str += (p.wordList.List[i].String() + " ")
		}
	}
	return str
}
