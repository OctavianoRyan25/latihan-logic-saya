package main

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ==========================================
// 1. DATA STRUCTURES
// ==========================================

// --- Singly Linked List ---

type Node struct {
	Data any
	Next *Node
}

func NewNode(data any) *Node {
	return &Node{Data: data}
}

type LinkedList struct {
	Head *Node
	Tail *Node
}

func NewLinkedList() *LinkedList {
	return &LinkedList{}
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

func (l *LinkedList) Delete() {
	if l.Head == nil {
		return
	}
	if l.Head == l.Tail {
		l.Head = nil
		l.Tail = nil
		return
	}

	curr := l.Head
	for curr.Next != l.Tail {
		curr = curr.Next
	}
	curr.Next = nil
	l.Tail = curr
}

func (l *LinkedList) Print() {
	curr := l.Head
	for curr != nil {
		fmt.Println(curr.Data)
		curr = curr.Next
	}
}

// --- Doubly Linked List ---

type DllNode struct {
	Data any
	Next *DllNode
	Prev *DllNode
}

func NewDllNode(data any) *DllNode {
	return &DllNode{Data: data}
}

type DoubleLinkedListInterface interface {
	Append(i any)
	Prepend(i any)
	Print()
}

type DoubleLinkedList struct {
	Head *DllNode
	Tail *DllNode
}

// Compile-time interface check
var _ DoubleLinkedListInterface = (*DoubleLinkedList)(nil)

func NewDll() *DoubleLinkedList {
	return &DoubleLinkedList{}
}

func (d *DoubleLinkedList) Append(i any) {
	newNode := NewDllNode(i)
	if d.Head == nil {
		d.Head = newNode
		d.Tail = newNode
	} else {
		d.Tail.Next = newNode
		newNode.Prev = d.Tail
		d.Tail = newNode
	}
	fmt.Println("Append Berhasil")
}

func (d *DoubleLinkedList) Prepend(i any) {
	newNode := NewDllNode(i)
	if d.Head == nil {
		d.Head = newNode
		d.Tail = newNode
	} else {
		d.Head.Prev = newNode
		newNode.Next = d.Head
		d.Head = newNode
	}
	fmt.Println("Prepend Berhasil")
}

func (d *DoubleLinkedList) Find(data any) *DllNode {
	curr := d.Head
	for curr != nil {
		if reflect.DeepEqual(curr.Data, data) {
			return curr
		}
		curr = curr.Next
	}
	return nil
}

func (d *DoubleLinkedList) Print() {
	curr := d.Head
	for curr != nil {
		fmt.Print(curr.Data, " ")
		curr = curr.Next
	}
	fmt.Println()
}

// --- Stack ---

type Stack struct {
	elements []any
}

func NewStack() *Stack {
	return &Stack{
		elements: []any{},
	}
}

func (s *Stack) Push(val any) {
	s.elements = append(s.elements, val)
	fmt.Println("Push Berhasil:", s.elements)
}

func (s *Stack) Pop() {
	if len(s.elements) == 0 {
		fmt.Println("Stack kosong wok")
		return
	}
	top := len(s.elements) - 1
	s.elements = s.elements[:top]
	fmt.Println("Pop Berhasil:", s.elements)
}

func (s *Stack) Print() {
	fmt.Println(s.elements...)
}

// Queue
type Queue struct {
	Data []int
	Mu   sync.Mutex
}

func NewQueue() *Queue {
	return &Queue{
		Data: make([]int, 0),
	}
}

func (q *Queue) Enqueue(i int) {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	q.Data = append(q.Data, i)
	fmt.Println("Berhasil push queue", q.Data)
}

func (q *Queue) Dequeue() {
	if len(q.Data) < 1 {
		fmt.Println("Queue Kosong")
	}
	q.Mu.Lock()
	defer q.Mu.Unlock()
	q.Data = q.Data[1:len(q.Data)]
	fmt.Println("Berhasil pop queue")
}

func (q *Queue) Print() {
	for i := 0; i < len(q.Data); i++ {
		fmt.Print(q.Data[i], "\n")
	}
}

// ==========================================
// 2. STRING & HASH MAP
// ==========================================

// FirstNonRepeatingChar mencari indeks karakter pertama yang tidak berulang.
// Time: O(n) | Space: O(k) dengan k = jumlah karakter unik.
func FirstNonRepeatingChar(str string) int {
	freq := make(map[rune]int)
	for _, v := range str {
		freq[v]++
	}
	for i, v := range str {
		if freq[v] == 1 {
			return i
		}
	}
	return -1
}

// ValidParentheses memeriksa apakah pasangan tanda kurung valid menggunakan Stack.
// Time: O(n) | Space: O(n)
func ValidParentheses(str string) bool {
	pairing := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}
	stack := []rune{}

	for _, v := range str {
		if match, ok := pairing[v]; ok {
			// cek top stack apakah match dengan parentheses current
			if len(stack) > 0 && stack[len(stack)-1] == match {
				stack = stack[:len(stack)-1] // pop
			} else {
				return false
			}
		} else {
			stack = append(stack, v) // push
		}
	}
	return len(stack) == 0
}

// Palindrome memeriksa apakah string palindrom (mengabaikan spasi dan tanda baca).
// Time: O(n) | Space: O(n)
func Palindrome(s string) bool {
	clean := strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	re := regexp.MustCompile(`\p{P}+`)
	clean = re.ReplaceAllString(clean, "")

	for i := 0; i < len(clean)/2; i++ {
		if clean[i] != clean[len(clean)-i-1] {
			return false
		}
	}
	return true
}

// isAnagram memeriksa apakah dua string adalah anagram.
// Time: O(n) | Space: O(k)
func isAnagram(s, p string) bool {
	if len(s) != len(p) {
		return false
	}

	freq := make(map[rune]int)
	for _, v := range s {
		freq[v]++
	}
	for _, v := range p {
		freq[v]--
	}
	for _, count := range freq {
		if count != 0 {
			return false
		}
	}
	return true
}

// findAnagrams mencari semua indeks awal substring di s yang merupakan anagram dari p.
// Time: O(n * m) | Space: O(1) di luar output slice.
func findAnagrams(s, p string) []int {
	res := []int{}
	for i := 0; i <= len(s)-len(p); i++ {
		if isAnagram(s[i:i+len(p)], p) {
			res = append(res, i)
		}
	}
	return res
}

// lengthOfLongestSubstring mencari panjang substring terpanjang tanpa karakter berulang.
// Time: O(n^2) | Space: O(n)
func lengthOfLongestSubstring(s string) int {
	maxLen := 0
	for i := 0; i < len(s); i++ {
		var subs strings.Builder
		for j := i; j < len(s); j++ {
			if strings.Contains(subs.String(), string(s[j])) {
				break
			}
			subs.WriteByte(s[j])
			if subs.Len() > maxLen {
				maxLen = subs.Len()
			}
		}
	}
	return maxLen
}

// RomanToInt mengonversi angka Romawi menjadi integer.
// Time: O(n) | Space: O(1)
func RomanToInt(str string) int {
	romans := map[byte]int{
		'M': 1000,
		'D': 500,
		'C': 100,
		'L': 50,
		'X': 10,
		'V': 5,
		'I': 1,
	}

	res := 0
	for i := 0; i < len(str); i++ {
		curr, ok := romans[str[i]]
		if !ok {
			fmt.Println("Karakter tidak valid:", string(str[i]))
			return -1
		}

		if i+1 < len(str) && curr < romans[str[i+1]] {
			res -= curr
		} else {
			res += curr
		}
	}
	return res
}

// ==========================================
// 3. ARRAY & SEARCHING
// ==========================================

// TwoSums mengembalikan dua indeks yang nilainya jika dijumlahkan sama dengan target.
// Time: O(n) | Space: O(n)
func TwoSums(arr []int, target int) []int {
	seen := make(map[int]int)
	for i, v := range arr {
		complement := target - v
		if idx, ok := seen[complement]; ok {
			return []int{idx, i}
		}
		seen[v] = i
	}
	return []int{}
}

// RotatedArray memutar elemen array ke kanan sebanyak `rotate` langkah.
// Time: O(n) | Space: O(n)
func RotatedArray(arr []int, rotate int) []int {
	if len(arr) == 0 {
		return arr
	}
	mod := rotate % len(arr)
	part1 := arr[:len(arr)-mod]
	part2 := arr[len(arr)-mod:]

	res := make([]int, 0, len(arr))
	res = append(res, part2...)
	res = append(res, part1...)
	return res
}

// BinarySearch mencari indeks target pada array yang sudah terurut (ascending).
// Time: O(log n) | Space: O(1)
func BinarySearch(arr []int, target int) int {
	left, right := 0, len(arr)-1
	for left <= right {
		middle := left + (right-left)/2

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

// ==========================================
// 4. MATH & NUMBERS
// ==========================================

// isPrime memeriksa apakah bilangan bulat adalah bilangan prima.
// Time: O(sqrt(n)) | Space: O(1)
func isPrime(in int) bool {
	if in < 2 {
		return false
	}
	for i := 2; i*i <= in; i++ {
		if in%i == 0 {
			return false
		}
	}
	return true
}

// isEmirp memeriksa apakah sebuah bilangan dan kebalikannya sama-sama prima.
func isEmirp(in int) bool {
	return isPrime(in) && isPrime(reverse(in))
}

func reverse(in int) int {
	conv := strconv.Itoa(in)
	var sb strings.Builder
	for i := len(conv) - 1; i >= 0; i-- {
		sb.WriteByte(conv[i])
	}
	result, _ := strconv.Atoi(sb.String())
	return result
}

// Fibonacci
func Fibonacci(args int) []int {
	init1, init2 := 0, 1
	res := make([]int, 0)
	res = append(res, init1, init2)

	i := 0
	for res[i]+res[i+1] < args {
		res = append(res, res[i]+res[i+1])
		i++
	}
	return res
}

// Plus One
func plusOne(digits []int) []int {
	convert := 0
	for i, v := range digits {
		convert = convert + int(math.Pow(10, float64(len(digits)-i-1)))*int(v)
		fmt.Println(convert)
	}
	convert += 1
	fmt.Println(convert)
	res := make([]int, 0)
	cihuy := strconv.Itoa(convert)
	for _, v := range cihuy {
		conv, _ := strconv.Atoi(string(v))
		res = append(res, conv)
	}
	return res
}

// Bubble sort
func BubbleSort(arr []int) []int {
	start := time.Now()

	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
	fmt.Println(time.Since(start))
	return arr
}

// ==========================================
// MAIN (TESTING AREA)
// ==========================================

func main() {
	// --- Test Stack ---
	fmt.Println("--- Stack ---")
	stacks := NewStack()
	stacks.Push(10)
	stacks.Push(20)
	stacks.Pop()
	stacks.Print()

	fmt.Println("--- Queue ---")
	queue := NewQueue()
	queue.Enqueue(10)
	queue.Enqueue(20)
	queue.Enqueue(30)
	queue.Enqueue(40)
	queue.Dequeue()
	queue.Print()

	fmt.Println("--- Anagrams ---")
	fmt.Println(findAnagrams("cbaebabacd", "abc"))
	fmt.Println(findAnagrams("abab", "ab"))
	fmt.Println(isAnagram("cab", "abc"))

	fmt.Println("--- Roman To Int ---")
	fmt.Println(RomanToInt("IV"))
	fmt.Println(RomanToInt("XIX"))
	fmt.Println(RomanToInt("XXX"))
	fmt.Println(RomanToInt("MMXXVI"))

	fmt.Println("--- Fibonacci ---")
	fmt.Println(Fibonacci(100))

	initialvar := 10
	ptr1 := &initialvar
	ptr2 := &ptr1

	// pointer -> alamat memori dari initialvar
	fmt.Println(initialvar, &initialvar, ptr1, *ptr1, *ptr2, **ptr2)

	fmt.Println(plusOne([]int{1, 2, 3}))
	fmt.Println(BubbleSort([]int{6, 6, 10, 2, 3, 7, 14}))

	// Uncomment blok di bawah untuk menguji fungsi lainnya:
	/*
		// Linked List
		list := NewLinkedList()
		list.Append(1)
		list.Append(2)
		list.Append(3)
		list.Print()
		fmt.Println("======")
		list.Delete()
		list.Print()

		// Doubly Linked List
		dll := NewDll()
		dll.Append(12)
		dll.Append(13)
		dll.Prepend(11)
		dll.Print()
		if node := dll.Find(12); node != nil {
			fmt.Println("Found:", node.Data)
		}

		// String & Array Algorithms
		fmt.Println(FirstNonRepeatingChar("octavianoc"))
		fmt.Println(ValidParentheses("{{}}"))
		fmt.Println(ValidParentheses("[)"))
		fmt.Println(Palindrome("kasurrusak"))
		fmt.Println(Palindrome("katak"))
		fmt.Println(isPrime(2), isPrime(10), isPrime(99))
		fmt.Println(isEmirp(13), isEmirp(107))
		fmt.Println(BinarySearch([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 5))
		fmt.Println(RotatedArray([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 11))
		fmt.Println(lengthOfLongestSubstring("absabsbb"))
		fmt.Println(lengthOfLongestSubstring("abcdadjas"))
	*/
}
