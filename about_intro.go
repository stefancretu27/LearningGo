package main

import (
	"fmt"
	"strconv"
	"sync"
	"reflect"
)
/**
* 1. A programming paradigm is a fundamental style or approach to programming. It defines how you structure and organize your code, and how you think about solving problems.
* Some common paradigms include:
*	- Imperative: Code describes how to do things step by step (e.g., C, Go).
*	- Declarative: Code describes what to do, not how (e.g., SQL, HTML).
*	- Object-Oriented: Organizes code around objects and classes (e.g., Java, C++).
*	- Functional: Emphasizes pure functions and immutability (e.g., Haskell, parts of JavaScript).
*	- Procedural: A subtype of imperative, focused on procedures/functions (e.g., C, Pascal).
*	- Concurrent/Parallel: Focused on executing multiple tasks simultaneously (e.g., Go, Erlang).
*
* Go's Paradigms
*	- Imperative
*	- Procedural
*	- Concurrent (via goroutines and channels)
*	- It’s not object-oriented in the traditional sense (no classes or inheritance), but it supports composition and interfaces, which enable similar patterns.
*
* 2. Idioms are like micro-patterns that are tailored to the language's syntax, semantics, and philosophy.
*
* 3. About Go
*	- Go is a general-purpose language, designed to have a simpler syntax and to compile faster than C/C++, with focus on concurrency and sytems programming
*	- It is strongly typed (a programming language is strongly typed if it demands the specification of data types) and garbage collected
*	- Source code is Unicode text encoded in UTF-8.
*	- Compilation: likewise C, it is fully compiled. The compilation output is a single static binary, with all dependecies linked within
*	- OOP: not supported
*	- Overloading: not supported
*	- Inheritance: not supported
*	- Classes: only structs, which can nest other structs => composition/aggregation
*	- Data access specifier: unlike c++, which has public/private/protected, Go uses starting capital letter for publicly accessible data, 
*	and small starting letter for private, both at struct level, and at package level
*	- Manual memory management: no, as it uses a garbage collector, included in the runtime library, that is compiled together with the executable
*	- Templates: uses generics, a similar concept
*
* 4.Comments serve as program documentation. There are two forms:
*		a. Line comments start with the character sequence // and stop at the end of the line.
*		b. General comments start with the character sequence /* and stop with the first subsequent character sequence * /.
*	- A comment cannot start inside a rune or string literal, or inside a comment.
*
* 5. Tokens
*	- Tokens form the vocabulary of the Go language. 
*	- There are four classes: identifiers, keywords, operators and punctuation, and literals
*
* 5.1. Identifiers:
*	- Identifiers name program entities such as variables and types
*	- An identifier is a sequence of one or more letters and digits. The first character in an identifier must be a letter.
*	- some are predeclared in the language standard library
*		-> Types: any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr
*		-> Constants: true false iota
*		-> Zero value: nil
*		-> Functions: append cap clear close complex copy delete imag len make max min new panic print println real recover
*
* 5.2 Keywords:
*	- The following keywords are reserved and may not be used as identifiers: break default func interface select case defer go map struct
*		chan else  goto package switch const fallthrough if range type continue for import return var
*
* 5.3 Operators and punctuation:
*	- +  &  += &=  &&  ==  !=  (  )  -  | -=  |=   ||  <   <=  [  ] *  ^  *=  ^=  <-  >  >=  {  } /  <<  /=  <<=  ++  =   :=  ,  ;
* %  >>  %=  >>=  --  !  ...  .  :  &^   &^= (x &^ y means: Take x and clear (set to 0) all bits that are set in y.)   ~ (bitwise not)
*
* 5.4 Literals:
*	5.4.1 Integers:
*		- An integer literal is a sequence of digits representing an integer constant. An optional prefix sets a non-decimal base: 0b or 0B for binary, 0, 0o, or 0O for octal, 
*	and 0x or 0X for hexadecimal, which can be optionally delimited by an underscore (0b1011011 or 0b_1011011, 42 or 4_2 are similar) A single 0 is considered a decimal zero. 
*		- For readability, an underscore character _ may appear after a base prefix or between successive digits; such underscores do not change the literal's value.
*		eg: _42         // an identifier, not an integer literal
*			42_         // invalid: _ must separate successive digits
*			4__2        // invalid: only one _ at a time
*			0_xBadFace  // invalid: _ must separate successive digits
*	5.4.2 Floating-point:
*		- A floating-point literal is a decimal or hexadecimal representation of a floating-point constant.
*		- A decimal floating-point literal consists of an integer part (decimal digits), a decimal point, a fractional part (decimal digits), and an exponent part 
*	(e or E followed by an optional sign and decimal digits). One of the integer part or the fractional part may be elided; one of the decimal point or the exponent part may be elided.
*		eg: 2.71828 	1.e+0	6.67428e-11		1E6		.25		.12345E+5	1_5.// == 15.0		0.15e+0_2 // == 15.0
*		- A hexadecimal floating-point literal consists of a 0x or 0X prefix, an integer part (hexadecimal digits), a radix point, a fractional part (hexadecimal digits), 
*	and an exponent part (p or P followed by an optional sign and decimal digits). One of the integer part or the fractional part may be elided; the radix point may be elided as well, but the exponent part is required.
*/

func Arrays() {
	fmt.Println("-------------------------------Arrays---------------------------")
	/*
	* An array is a numbered sequence of elements of a single type, called the element type. The number of elements is called the length of the array and is never negative.
	* The length of the array must evaluate to a non-negative constant representable by a value of type int, it never changes during array's instance lifetime and can be retrieved using the built-in function len(a).
	* The elements can be addressed by integer indices 0 through len(a)-1.
	* Array types are always one-dimensional but may be composed to form multi-dimensional types.
	* Uninitialized array is not nil, but evaluates to empty array of that length (arr==[5]int{})
	* An array can be sliced: arr[index first wanted element : index past last wanted element]
	 */

	var arr1 [5]int
	//fmt.Println("arr1==nil:", arr1 == nil)		=>invalid operation: arr1 == nil (mismatched types [5]int and untyped nil)
	fmt.Println("arr1==[5]int{}:", arr1 == [5]int{})
	//arr1 = [4]int{1, 2, 3, 4}		=> cannot use [4]int{…} (value of type [4]int) as [5]int value in assignment
	//arr1 = [6]int{0, 1, 2, 3, 4, 5}	=> cannot use [6]int{…} (value of type [6]int) as [5]int value in assignment
	arr1 = [5]int{0, 1, 2, 3, 4}
	fmt.Println("Print arr1:", arr1, "len:", len(arr1), "cap", cap(arr1))

	for idx := 0; idx < len(arr1); idx++ {
		fmt.Printf("arr1[%d]:%d ", idx, arr1[idx])
	}
	fmt.Println()

	arr2 := arr1[1:4]
	fmt.Println("Print arr2:", arr2, "len:", len(arr2), "cap", cap(arr2))
	for idx := 0; idx < len(arr2); idx++ {
		fmt.Printf("arr2[%d]: %d", idx, arr2[idx])
	}

	mat2D := [2][3]int{
		{11, 12, 13},
		{-1, -2, -3},
	}
	fmt.Println("mat2D:", mat2D, "len(mat2D):", len(mat2D), "cap(mat2D)", cap(mat2D), "len(mat2D[0]):", len(mat2D[0]), "cap(mat2D[1])", cap(mat2D[1]))

	for idx := 0; idx < len(mat2D); idx++ {
		for idy := 0; idy < len(mat2D[idx]); idy++ {
			fmt.Printf("mat2D[%d][%d]:%d ", idx, idy, mat2D[idx][idy])
		}
		fmt.Println()
	}

	mat3D := [2][2][3]int{
		{{11, 12, 13}, {1001, 1002, 1003}},
		{{-1, -2, -3}, {55, 56, 57}},
	}
	fmt.Println("mat3D:", mat3D, "len(mat2D):", len(mat3D), "cap(mat3D)", cap(mat3D), "len(mat3D[0]):", len(mat3D[0]), "cap(mat3D[1])", cap(mat3D[1]), len(mat3D[0]), "cap(mat3D[1][1])", cap(mat3D[1][1]))

	for idx := 0; idx < len(mat3D); idx++ {
		for idy := 0; idy < len(mat3D[idx]); idy++ {
			for idz := 0; idz < len(mat3D[idx][idy]); idz++ {
				fmt.Printf("mat3D[%d][%d][%d]:%d ", idx, idy, idz, mat3D[idx][idy][idz])
			}
			fmt.Println()
		}
		fmt.Println()
	}

	//An array can have elemnts of different types, by specifying its typer as interface{}/any
	arrAny := [3]interface{}{}
	arrAny[0] = "zero"
	arrAny[1] = '1'
	arrAny[2] = 2.7182
	fmt.Println("arrAny:", arrAny)
	for idx, val := range arrAny {
		fmt.Println(idx, val)
	}
}

func Slices() {
	fmt.Println("-------------------------------Slices---------------------------")
	/*
	* A slice is a dynamic container of elements of the same type, providing flexible  access to an underlying array. The number of elements is called the length of the slice and is never negative.
	* A slice, once initialized, is always associated with an underlying array that holds its elements. A slice therefore shares storage with its array and with other slices of the same array; by contrast,
	* distinct arrays always represent distinct storage.
	* The length of a slice s can be discovered by the built-in function len; unlike with arrays it may change during execution. The elements can be addressed by integer indices 0 through len(s)-1.
	* The slice index of a given element may be less than the index of the same element in the underlying array.
	* The array underlying a slice may extend past the end of the slice. The capacity is a measure of that extent: it is the sum of the length of the slice and the length of the array beyond the slice;
	* a slice of length up to that capacity can be created by slicing a new one from the original slice. The capacity of a slice a can be discovered using the built-in function cap(a).
	* Length changes dynamically as elements are added or removed, while capacity is fixed until a new array is allocated.
	* make([]T, length, capacity): A slice created with make always allocates a new, hidden array to which the returned slice value refers => make([]int, 50, 100) is same as allocate and slicing array new([100]int)[0:50]
	 */

	var slice0 []int
	slice1 := make([]int, 4, 7)
	fmt.Println("slice0 ==nil:", slice0 == nil, "slice1 ==nil:", slice1 == nil)
	//fmt.Println("slice1 ==[5]int{}:", slice1 == [5]int{})		=> invalid operation: slice1 == [5]int{} (mismatched types []int and [5]int)
	slice1 = []int{1, 2, 3, 4}
	fmt.Println("Print slice1 :", slice1, "len:", len(slice1), "cap", cap(slice1))
	slice1 = []int{0, 1, 2, 3, 4, 5}
	fmt.Println("Print slice1 :", slice1, "len:", len(slice1), "cap", cap(slice1))
	slice1 = slice1[0 : len(slice1)-1]
	fmt.Println("Print slice1 :", slice1, "len:", len(slice1), "cap", cap(slice1))
	slice1 = slice1[0:cap(slice1)]
	fmt.Println("Print slice1 :", slice1, "len:", len(slice1), "cap", cap(slice1))

	for idx := 0; idx < len(slice1); idx++ {
		fmt.Printf("slice1 [%d]:%d ", idx, slice1[idx])
	}
	fmt.Println()

	var slice2 []int
	arr2 := [4]int{99, 100, 101, 102}
	//slice2 = arr2		=> cannot use arr2 (variable of type [4]int) as []int value in assignment
	slice2 = arr2[:]
	fmt.Println("slice2 = arr2[:]", slice2, arr2)
	var arr3 [4]int
	//arr3 = slice2[:]	=> cannot use slice2[:] (value of type []int) as [4]int value in assignment
	copy(arr3[:], slice2)
	fmt.Println("copy(arr3[:], slice2)", slice2, arr3)

	mat2D := [][]int{
		{11, 12, 13},
		{-1, -2, -3},
	}
	fmt.Println("mat2D:", mat2D, "len(mat2D):", len(mat2D), "cap(mat2D)", cap(mat2D), "len(mat2D[0]):", len(mat2D[0]), "cap(mat2D[1])", cap(mat2D[1]))

	for idx := 0; idx < len(mat2D); idx++ {
		for idy := 0; idy < len(mat2D[idx]); idy++ {
			fmt.Printf("mat2D[%d][%d]:%d ", idx, idy, mat2D[idx][idy])
		}
		fmt.Println()
	}

	mat3D := [][][]int{
		{{11, 12, 13}, {1001, 1002, 1003}},
		{{-1, -2, -3}, {55, 56, 57}},
	}
	fmt.Println("mat3D:", mat3D, "len(mat2D):", len(mat3D), "cap(mat3D)", cap(mat3D), "len(mat3D[0]):", len(mat3D[0]), "cap(mat3D[1])", cap(mat3D[1]), len(mat3D[0]), "cap(mat3D[1][1])", cap(mat3D[1][1]))

	for idx := 0; idx < len(mat3D); idx++ {
		for idy := 0; idy < len(mat3D[idx]); idy++ {
			for idz := 0; idz < len(mat3D[idx][idy]); idz++ {
				fmt.Printf("mat3D[%d][%d][%d]:%d ", idx, idy, idz, mat3D[idx][idy][idz])
			}
			fmt.Println()
		}
		fmt.Println()
	}

	//A slice can hold elements of distinct types if created with any/interface{} type
	sliceAny := make([]any, 5)
	sliceAny[0] = '0'
	sliceAny[1] = "one"
	sliceAny[2] = true
	sliceAny[3] = 3.14159
	sliceAny[4] = 4
	//range based loop returns {index, value} pair: for idx, val := range sequence
	for idx, elem := range sliceAny {
		fmt.Println(idx, elem)
	}
}

func Maps() {
	fmt.Println("-------------------------------Map---------------------------")
	/*
	* A map is an unordered container of elements of the same types (element type) identified by unique keys of another type (key type). The value of an uninitialized map is nil.
	* The comparison operators == and != must be fully defined for operands of the key type, to ensure uniqueness; thus the key type must not be a function, map, or slice.
	* The number of map elements is called its length. For a map m, it can be discovered using the built-in function len and may change during execution.
	* Elements may be added during execution using assignments and retrieved with index expressions; they may be removed with the delete and clear built-in functions, that don't return.
	* A new, empty map value is made using the built-in function make, which takes the map type and an optional capacity hint as arguments: make(map[string]int, 100)
	 */

	var map1 map[string]float64
	fmt.Println("map1 == nil", map1 == nil) // map1 == map[string]float64{}) => invalid operation: map1 == map[string]float64{} (map can only be compared to nil)
	map1 = make(map[string]float64)
	map1["pi"] = 3.14159
	map1["euler"] = 2.7182
	fmt.Println("map1:", map1, "len:", len(map1))
	delete(map1, "non existent key") //=> no return value, doesn't panic if the key is not found

	fmt.Println("Iterate over a map using key, value := range mymap")
	map2 := map1
	fmt.Println("map1:", map1, "map2:", map2)
	for key, value := range map2 {
		fmt.Printf("map2[%s] %f value %f ", key, map2[key], value)
	}
	fmt.Println()

	fmt.Println("O(1) map search by key")
	if value, exists := map1["pi"]; exists {
		fmt.Println("Found: ", value)
	} else {
		fmt.Println("Element not found in map")
	}
	if value, exists := map1["non existent key"]; exists {
		fmt.Println("Found: ", value)
	} else {
		fmt.Println("Element not found in map")
	}

	//map2 = map[int]bool{}   => cannot use map[int]bool{} (value of type map[int]bool) as map[string]float64 value in assignment

	//Generic maps where either key or value or both can be of type any/interface{}
	var mapAny map[string]any = map[string]any{}
	mapAny["float64"] = 3.14159
	mapAny["int"] = 0
	mapAny["char"] = 'c'
	fmt.Println("map[string]any:", mapAny)

	anyMapAny := make(map[any]any)
	anyMapAny[1] = "one"
	anyMapAny["one"] = 1
	anyMapAny[3.14159] = "pi"
	anyMapAny["pi"] = 3.14159
	fmt.Println("anyMapAny:", anyMapAny)

	anyMap := make(map[interface{}]int)
	anyMap["five"] = 5
	anyMap['0'] = 0
	anyMap[2] = 2
	fmt.Println("anyMap:", anyMap)
	for key, val := range anyMap {
		fmt.Println(key, val)
	}
	
}

func BuiltInTypesAndFunctions() {
	// The standrad packed defines a series of constants, functions and types

	// 1. Constants
	// 1.1 iota: defined as const iota = 0, it is an untyped integer of 0 value used to define the ordinal number of a const variable in a paranthesized definition of constants (like enum in C)
	const (
		First = iota
		Second
		Third
	)
	arr1 := [3]string{"str", "another str", "last str"}
	fmt.Println(First, Second, Third, arr1[First], arr1[Second], arr1[Third])
	// 1.2 true and false: defined as const (true = 0==0 false = 0!=0)
	myTrue := true
	var myFalse bool = false
	fmt.Println(myTrue, myFalse)

	// 2. Variable nil =  a predeclared identifier representing the zero value for a pointer, channel, func, interface, map, or slice type.
	func(*int, chan int, func(int, float64, string) int, interface{}, map[string]int, []int) {

	}(nil, nil, nil, nil, nil, nil)

	//3. Functions
	//3.1 append(slice []Type, elems ...Type) []Type = appends elements at the end of the slice, returning the new slice, having the same type. If slice capacity isn't enough, new underlying array will be allocated
	sliceInt := []int{1, 2, 3}
	sliceInt = append(sliceInt, 4, 5, 6, 7)
	//sliceInt = append(sliceInt , {8, 9, 10}...)	//syntax error: unexpected {, expected expression
	sliceInt = append(sliceInt, []int{8, 9, 10}...)
	fmt.Println("[append]:", sliceInt)

	// convert string to []byte slice, then append string to it
	sliceByte := append([]byte("Hello"), ", world"...)
	fmt.Println("[append] string to byte slice", sliceByte)

	//3.2 cap(v Type) = returns capacity of array (same as len), slice (max size it can reached without being reallocated), channel (buffer size, 0 for unbuffered), pointer to array (same as len)
	sliceCap := make([]int, 3, 5)
	arrCap := [4]float32{3.14159, 2.7182, -273.3, 0.000001}
	unbufChan := make(chan int)
	bufChan := make(chan int, 7)
	var arrPtr *[3]int = new([3]int)
	fmt.Println("[cap]:", cap(sliceCap), cap(arrCap), cap(unbufChan), cap(bufChan), cap(arrPtr))

	//3.3 len(v Type) = returns length, as number of elements it currently holds, of array, map, slice, string, channel (buffer size, 0 for unbuffered), pointer to array
	strLen := "hello"
	mapStrInt := map[string]int{
		"key":   1,
		"value": 2,
	}
	fmt.Println("[len]:", len(sliceCap), len(arrCap), len(unbufChan), len(bufChan), len(arrPtr), len(strLen), len(mapStrInt))

	// 3.4 clear[T ~[]Type | ~map[Type]Type1](t T) = clears maps, deleting all entries, resulting in len(map)=0, and slices, setting all elements (len size) to zero value of that type, preserving the length of the slice
	sliceAny := make([]any, 3)
	sliceAny[0] = 'a'
	sliceAny[1] = 1.1
	sliceAny[2] = "two"
	sliceIntPtr := make([]*int, 2)
	sliceIntPtr = []*int{new(int), new(int)}
	clear(mapStrInt)
	clear(sliceByte)
	clear(sliceAny)
	clear(sliceIntPtr)
	fmt.Println("[clear]:", mapStrInt, sliceByte, sliceAny, sliceIntPtr, len(mapStrInt), len(sliceByte))

	// 3.5 delete(m map[Type]Type1, key Type) = deletes the element with the specified key (m[key]) from the map. If map is nil or there is no such element, delete is a no-op.
	mapAny := make(map[int]any, 4)
	mapAny[0] = 0
	mapAny[1] = 'i'
	mapAny[2] = "two"
	mapAny[3] = 3.14159
	delete(mapAny, 5)
	fmt.Println("[delete] no op", mapAny)
	delete(mapAny, 2)
	fmt.Println("[delete]", mapAny)

	//3.6 close(c chan<- Type) = closes a channel which is either bidirectional ar send only. val, ok := <-c sets ok to false for a closed channel
	// It should be executed only by the sender, never the receiver, and has the effect of shutting down the channel after the last sent value is received
	close(bufChan)
	close(unbufChan)
	sendChan := make(chan<- int)
	//recvChan := make(<-chan int)
	close(sendChan)
	//close(recvChan)	// cannot close receive-only channel recvChan (variable of type <-chan int)
	fmt.Println("[close]:", len(unbufChan), len(bufChan), cap(unbufChan), cap(bufChan))

	// 3.7 copy(dst, src []Type) int = copies elements from a source slice into a destination slice, that must be allocated. Also, will copy bytes from a string to a slice of bytes. Returns, the number of elements copied.
	sliceAny = make([]any, 4)
	sliceAny[0] = 0
	sliceAny[1] = 'i'
	sliceAny[2] = "two"
	sliceAny[3] = 3.14159
	sliceAnyDest := make([]any, 4)
	sliceByteDest := make([]byte, len(strLen))
	fmt.Println("[copy]", copy(sliceAnyDest, sliceAny), sliceAnyDest, copy(sliceByteDest, strLen), sliceByteDest)

	// 3.8 make(t Type, size ...IntegerType) Type = allocates and initializes an object of type slice, map, or chan.
	// Like new, the first argument is a type, not a value. Unlike new, make's return type is the same as the type of its argument, not a pointer to it
	// Slice: The size specifies the length and is mandatory. A second integer argument may be provided to specify a different capacity
	// Map: An empty map is allocated with enough space to hold the specified number of elements. The size may be omitted, in which case a small starting size is allocated.
	// Channel: The channel's buffer is initialized with the specified buffer capacity. If zero, or the size is omitted, the channel is unbuffered.
	sliceMake := make([]int, 0)
	mapMake := make(map[any]int, 0)
	chanMake := make(chan string, 0) //still unbuf
	fmt.Println("[make]", sliceMake, mapMake, len(chanMake))

	// 3.9 new(TypeOrExpr) *Type = allocates a new, initialized variable and returns a pointer to it. It accepts a single argument, which may be either a type or an expression.
	// If the argument is a type T, then new(T) allocates a variable of type T initialized to its zero value. Otherwise, the argument is an expression x and new(x) allocates a variable of the type of x initialized to the value of x
	var ptrInt *int = new(int)
	*ptrInt = 3
	arrayPtr := new([3]string)
	arrayPtr = &[3]string{"pointer", "to", "array"}
	ptrArrayPtr := new([2]*int)
	ptrArrayPtr[0] = new(int)
	*ptrArrayPtr[0] = 0
	ptrArrayPtr[1] = new(int)
	*ptrArrayPtr[0] = 1
	fmt.Println("[array]", *ptrInt, *arrayPtr, *ptrArrayPtr)

	//3.10 max[T cmp.Ordered](x T, y ...T) T = returns the largest value of a fixed number of arguments of cmp.Ordered types. There must be at least one argument
	maxRes := max('q', 'a', '1', 'X', 'A')

	//3.11 min[T cmp.Ordered](x T, y ...T) T = returns the smallest value of a fixed number of arguments of cmp.Ordered types. There must be at least one argument
	minRes := min("fox", "bear", "dog", "lion")
	fmt.Println("[max min]:", maxRes, minRes)

	// 3.12 panic(v any) = stops normal execution of the current goroutine. When a function F calls panic, normal execution of F stops immediately, but all of its defrred functions continue normally,
	// then F returns to the caller. To the caller G, the invocation of F then behaves like a call to panic, terminating G's execution and running any deferred functions.
	// This continues until all functions in the executing goroutine have stopped, in reverse order => calling panic in a given function, within a goroutine, terminates all callers in that goroutine.
	// 3.13 recover() any = allows a program to manage behavior of a panicking goroutine. Executing a call to recover inside a deferred function (but not any function called by it) stops the panicking sequence
	// by restoring normal execution and retrieves the error value passed to the call of panic

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		fmt.Println("[panic][Function A executed in a goroutine] A Started!")
		defer func() {
			fmt.Println("[panic][Deferred func by function A] A Stopped!")
			recoveredErrMsg := recover()
			fmt.Println("[recover] A recovered with msg:", recoveredErrMsg)
			wg.Done()
		}()

		func() {
			fmt.Println("[panic][Function B invoked by A] B Started!")
			defer func() {
				fmt.Println("[panic][Deferred func by function B] B Stopped!")
			}()

			func() {
				fmt.Println("[panic][Function C invoked by B] C Started!")
				defer func() {
					fmt.Println("[panic][Deferred func by function C] C Stopped!")
				}()

				panic("[panic] panic in function C")

			}()

		}()

	}()
	wg.Wait()

	// 3.14 print(args ...Type) = formats its arguments in an implementation-specific way and writes the result to standard error, useful for debugging; it is not guaranteed to stay in the language.
	// 3.15 println(args ...Type) = formats its arguments in an implementation-specific way, adding spaces between then and newline at the end. It writes the result to standard error, useful for debugging;
	// it is not guaranteed to stay in the language.
	print("string", 3.14159, 'x', 5, sliceAny)
	fmt.Println()
	println("string", 3.14159, 'x', 5, sliceAny)

	// 3.16 complex(r, i FloatType) ComplexType = constructs a complex value from two floating-point values. The real and imaginary parts must be of the same size, either float32 or float64
	// the return value will be the corresponding complex type (complex64 for float32, complex128 for float64)
	// 3.17 real(c ComplexType) FloatType =  returns the real part of the complex number c. The return value will be floating point type corresponding to the type of c.
	// 3.18 imag(c ComplexType) FloatType = returns the imaginary part of the complex number c. The return value will be floating point type corresponding to the type of c.
	var rl32, img32 float32 = 3.14159, 2.7182
	var cmplx64 complex64 = complex(rl32, img32)
	fmt.Println("[complex]", cmplx64, "type of using reflect.TypeOf:", reflect.TypeOf(cmplx64))
	cmplx128 := complex(-3.14159, -2.7182)
	fmt.Println("[complex]", cmplx128, "type of using reflect.TypeOf:", reflect.TypeOf(cmplx128))
}

type IFace interface {
	PrintFields()
}

type Stringer interface {
	String() string
}

type MyStruct struct {
	data string
	id   int
	nr   float64
}

func (ms MyStruct) PrintFields() {
	fmt.Println("[IFace impl] data:", ms.data, "id:", ms.id, "nr:", ms.nr)
}

func (ms MyStruct) String() string {
	return "[Stringer interface impl] data: " + ms.data + " id: " + strconv.Itoa(ms.id) + " nr: " + strconv.FormatFloat(ms.nr, 'E', -1, 64)
}

// switch v := any(i).(type)
// any is just a type alias for interface{} in Go 1.18+.
// This form is used when i is not already an interface type.
// By wrapping with any(i), you convert i to an interface so that a type switch is possible.
func switchType(ms MyStruct) {
	fmt.Println("First switch any(instance).(type)")
	switch convertedType := any(ms).(type) {
	case Stringer:
		fmt.Println(convertedType.String())
	case IFace:
		convertedType.PrintFields()
	default:
		fmt.Println("Couldn't convert to any interface")
	}
	fmt.Println("Second switch any(instance).(type)")
	switch convertedType := any(ms).(type) {
	case IFace:
		convertedType.PrintFields()
	case Stringer:
		fmt.Println(convertedType.String())
	default:
		fmt.Println("Couldn't convert to any interface")
	}
}

// switch v := i.(type)
// Valid only in a type switch.
// i must be an interface type (e.g., interface{}, any, or a custom interface).
// The compiler checks the dynamic type stored in the interface.
func typeSwitch(iface IFace) {
	fmt.Println("First switch iface.(type)")
	switch convertedType := iface.(type) {
	case Stringer:
		fmt.Println(convertedType.String())
	case MyStruct:
		convertedType.PrintFields()
	default:
		fmt.Println("Couldn't convert to any interface")
	}

	fmt.Println("Second switch iface.(type)")
	switch convertedType := iface.(type) {
	case MyStruct:
		convertedType.PrintFields()
	case Stringer:
		fmt.Println(convertedType.String())
	default:
		fmt.Println("Couldn't convert to any interface")
	}
}

func goBasics(){
	intLiteral := 42
	intLiteralOctal := 0_657
	fmt.Println("int literal with underscore:", intLiteral, intLiteralOctal)
	//fmt.Println(1.e+0	6.67428e-11		1E6		.25		.12345E+5	1_5.)

	Arrays()
	Slices()
	Maps()
	BuiltInTypesAndFunctions()

	var i int = 17
	var f float64 = float64(i)
	fmt.Printf("%d %f\n", i, f)

	//assignment mismatch: 2 variables but int32 returns 1 value
	/*if val, ok := int32(f); ok {
		fmt.Printf("%s\n", val)
	}*/

	var iface IFace = MyStruct{
		data: "data",
		id:   23,
		nr:   3.14159,
	}

	iface.PrintFields()

	if stringer, ok := iface.(Stringer); ok {
		fmt.Println(stringer.String())
	}

	typeSwitch(iface)

	var ms MyStruct = MyStruct{
		data: "new data",
		id:   -273,
		nr:   2.7182,
	}
	switchType(ms)
}
