package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

type Node struct {
	Data any
	Next *Node
}

func NewNode(data any) *Node {
	return &Node{Data: data, Next: nil}
}

type LinkedList struct {
	Head *Node
	Tail *Node
}

func NewLinkedList() *LinkedList {
	return &LinkedList{Head: nil, Tail: nil}
}

func (l *LinkedList) Append(data any) {
	newNode := NewNode(data)
	if l.Head == nil {
		l.Head = newNode
	} else {
		l.Tail.Next = newNode
	}
	l.Tail = newNode
}

func (l *LinkedList) Print() {
	curr := l.Head
	for curr != nil {
		fmt.Println(curr.Data)
		curr = curr.Next
	}
}

func (l *LinkedList) Delete() {
	curr := l.Head
	for curr.Next != l.Tail {
		curr = curr.Next
	}
	curr.Next = nil
	l.Tail = curr
}

type DllNode struct {
	Data interface{}
	Next *DllNode
	Prev *DllNode
}

type DoubleLinkedListInterface interface {
	Append(i interface{})
	Prepend(i interface{})
	Print()
}

func NewDllNode(data interface{}) *DllNode {
	return &DllNode{
		Data: data,
	}
}

type DoubleLinkedList struct {
	Head *DllNode
	Tail *DllNode
}

var _ DoubleLinkedListInterface = (*DoubleLinkedList)(nil)

func NewDll() *DoubleLinkedList {
	return &DoubleLinkedList{}
}

func (d *DoubleLinkedList) Append(i interface{}) {
	newNode := NewDllNode(i)

	if d.Head == nil {
		d.Head = newNode
		d.Tail = newNode
	} else {
		d.Tail.Next = newNode //linking tail into new node
		newNode.Prev = d.Tail //linking new node prev into tail
		d.Tail = newNode      //change tail into new node
	}

	fmt.Println("Append Berhasil")
}

func (d *DoubleLinkedList) Prepend(i interface{}) {
	newNode := NewDllNode(i)

	if d.Head == nil {
		d.Head = newNode
		d.Tail = newNode
	} else {
		d.Head.Prev = newNode //linking head into new node
		newNode.Next = d.Head //linking new node prev into head
		d.Head = newNode      //change head into new node
	}

	fmt.Println("Append Berhasil")
}

func (d *DoubleLinkedList) Print() {
	curr := d.Head
	for curr != nil {
		fmt.Print(curr.Data, " ")
		curr = curr.Next
	}
}

func (d *DoubleLinkedList) Find(data interface{}) *DllNode {
	curr := d.Head

	for curr != nil {
		if reflect.DeepEqual(curr.Data, data) {
			return &DllNode{Data: curr.Data}
		}
		curr = curr.Next
	}
	return nil
}

// Soal 1
func FirstNonRepeatingChar(str string) int {
	mapp := make(map[string]int)
	for _, v := range str {
		mapp[string(v)]++
	}
	for i, v := range str {
		count, ok := mapp[string(v)]
		if ok && count < 2 {
			return i
		}
	}
	return -1
}

func ValidParentheses(str string) bool {
	pairing := map[rune]rune{')': '(', ']': '[', '}': '{'}
	stack := []rune{}
	for _, v := range str {
		match, ok := pairing[v]
		if ok {
			// jika stack ada isinya dan top stack match dengan key
			if len(stack) > 0 && stack[len(stack)-1] == match {
				// pop
				n := len(stack) - 1
				stack = stack[:n]

			} else {
				// Jika stack kosong
				return false
			}
		} else {
			// push
			stack = append(stack, v)
		}
	}
	return len(stack) == 0
}

func RotatedArray(arr []int, rotate int) []int {
	mod := rotate % len(arr)
	fmt.Println("modulus", mod)
	arr1 := arr[:len(arr)-mod]
	fmt.Println(arr1)
	arr2 := arr[len(arr)-mod:]
	fmt.Println(arr2)
	res := []int{}
	res = append(res, arr2...)
	res = append(res, arr1...)
	return res
}

func Palindrome(s string) bool {
	h1 := strings.TrimSpace(s)
	h2 := strings.ReplaceAll(h1, " ", "")
	re := regexp.MustCompile(`\p{P}+`)
	hasil := re.ReplaceAllString(h2, "")

	for i := 0; i < len(hasil)/2; i++ {
		if hasil[i] != hasil[len(hasil)-i-1] {
			return false
		}
	}

	return true
}

func TwoSums(arr []int, target int) []int {
	hasMap := map[int]int{}
	for i, v := range arr {
		f := target - v

		indexMap, ok := hasMap[f]
		if ok {
			return []int{indexMap, i}
		}

		hasMap[v] = i

	}

	return []int{}
}

func Anagram(s, r string) bool {
	mapp := map[string]int{}
	for _, v := range s {
		mapp[string(v)]++
	}

	for _, v := range r {
		mapp[string(v)]--
	}

	for _, v := range mapp {
		if v != 0 {
			return false
		}
	}

	return true
}

func isPrime(in int) bool {
	for i := 2; i*i <= in; i++ {
		if in%i == 0 {
			return false
		}
	}
	return true
}

func isEmirp(in int) bool {
	if isPrime(in) && isPrime(reverse(in)) {
		return true
	}
	return false
}

func reverse(in int) int {
	conv := strconv.Itoa(in)
	// res := ""
	var sb strings.Builder
	for i := 0; i < len(conv); i++ {
		// res += string(conv[len(conv)-i-1])
		sb.WriteByte(conv[len(conv)-i-1])
	}
	result, _ := strconv.Atoi(sb.String())
	return result
}

func BinarySearch(arr []int, target int) int {
	left := 0
	right := len(arr) - 1
	for left <= right {
		middle := (right + left) / 2

		if target == arr[middle] {
			return middle
		}

		if target > arr[middle] {
			left = middle + 1
		} else {
			right = middle - 1
		}
	}
	return -1
}

func lengthOfLongestSubstring(s string) int {
	max := 0
	for i := 0; i < len(s); i++ {
		var subs strings.Builder
		for j := i; j < len(s); j++ {
			if strings.Contains(subs.String(), string(s[j])) {
				break
			}
			subs.WriteString(string(s[j]))
			if subs.Len() > max {
				max = subs.Len()
			}
		}
	}
	return max
}

func findAnagrams(s string, p string) []int {
	res := []int{}
	for i := 0; i <= len(s)-len(p); i++ {
		tempSubstring := s[i : i+len(p)]
		if isAnagram(tempSubstring, p) {
			res = append(res, i)
		}
	}
	return res
}

func isAnagram(s, p string) bool {
	if len(s) != len(p) {
		return false
	}

	mapp := map[string]int{}

	for _, v := range s {
		mapp[string(v)]++
	}

	for _, v := range p {
		mapp[string(v)]--
	}

	for _, v := range mapp {
		if v != 0 {
			return false
		}
	}

	return true
}

func RomanToInt(str string) int {
	romans := map[rune]int{
		'M': 1000,
		'D': 500,
		'C': 100,
		'L': 50,
		'X': 10,
		'V': 5,
		'I': 1,
	}

	var res int

	for i, v := range str {
		last := len(str) - 1
		if i != last {
			curr, ok := romans[v]
			next, ok2 := romans[rune(str[i+1])]
			if !ok || !ok2 {
				fmt.Println("Tidak ketemu", string(v))
				return -1
			}

			if curr >= next {
				res += curr
			} else {
				res -= curr
			}
		} else {
			curr, _ := romans[v]
			res += curr
		}
	}

	return res
}

type Stack struct {
	elements []any
}

func NewStack() *Stack {
	return &Stack{
		elements: []any{},
	}
}

func (s *Stack) Pop() {
	if len(s.elements) == 0 {
		fmt.Println("Stack kosong wok")
	}
	top := len(s.elements) - 1
	s.elements = s.elements[:top]
	fmt.Println("Pop Berhasil", s.elements)
}

func (s *Stack) Push(args any) {
	s.elements = append(s.elements, args)
	fmt.Println("Push Berhasil", s.elements)
}

func (s *Stack) Print() {
	fmt.Println(s.elements...)
	// for _, v := range s.elements {
	// 	str, _ := v.(string)
	// 	fmt.Println(str)
	// }
}

func main() {
	// Example usage of the LinkedList
	// list := NewLinkedList()
	// list.Append(1)
	// list.Append(2)
	// list.Append(3)
	// list.Print()
	// fmt.Println("======")
	// list.Delete()
	// list.Print()
	// list := NewDll()
	// list.Append(12)
	// list.Append(13)
	// list.Prepend(11)
	// list.Print()
	// w := list.Find(12)
	// fmt.Println(w.Data)

	stacks := NewStack()
	stacks.Push(10)
	stacks.Push(20)
	stacks.Pop()
	stacks.Print()

	// time.Sleep(time.Second*10)
	// fmt.Println(FirstNonRepeatingChar("octavianoc"))
	// fmt.Println(ValidParentheses("{{}}"))
	// fmt.Println(ValidParentheses("[)"))
	// fmt.Println(Palindrome("kasurrusak"))
	// fmt.Println(Palindrome("katak"))
	// fmt.Println(Palindrome("prabowo"))
	// fmt.Println(Anagram("suki", "siku"))
	// fmt.Println(Anagram("liar", "lari"))
	// fmt.Println(Anagram("prabowo", "jokowi"))
	// fmt.Println(isPrime(2))
	// fmt.Println(isPrime(3))
	// fmt.Println(isPrime(7))
	// fmt.Println(isPrime(10))
	// fmt.Println(isPrime(99))
	// fmt.Println(isEmirp(13))
	// fmt.Println(isEmirp(107))
	// fmt.Println(BinarySearch([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 5))
	// fmt.Println(BinarySearch([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 9))
	// fmt.Println(BinarySearch([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 1))
	// fmt.Println(BinarySearch([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 4))
	// fmt.Println(RotatedArray([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 11))
	// fmt.Println(lengthOfLongestSubstring("absabsbb"))
	// fmt.Println(lengthOfLongestSubstring("abcdadjas"))

	fmt.Println(findAnagrams("cbaebabacd", "abc"))
	fmt.Println(findAnagrams("abab", "ab"))
	fmt.Println(isAnagram("cab", "abc"))

	fmt.Println(RomanToInt("IV"))
	fmt.Println(RomanToInt("XIX"))
	fmt.Println(RomanToInt("XXX"))
	fmt.Println(RomanToInt("MMXXVI"))
}
