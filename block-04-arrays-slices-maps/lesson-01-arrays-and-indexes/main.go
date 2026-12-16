package main

import (
	"fmt"
	"unsafe"
)

func main() {
	a := [3]string{"fdsfsd", "65436", "15"}
	fmt.Println(len(a), unsafe.Sizeof(a), unsafe.Sizeof(a[0]))
	fmt.Printf("%p %p %p\n", &a[0], &a[1], &a[2])
	p0 := uintptr(unsafe.Pointer(&a[0]))
	p1 := uintptr(unsafe.Pointer(&a[1]))
	p2 := uintptr(unsafe.Pointer(&a[2]))
	
	fmt.Println(p1-p0, p2-p1) // 16 16
}
