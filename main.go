package main

import "os"

func main() {
	_ = os.Remove("x")
	os.Remove("y")
}
