package main

// package main: defines an executable program entrypoint.

// main is the program's entry function. Execution starts here.
func main() {
	// Call the concurrent weather fetcher and print results.
	PrintParallel()

	// Call the serial weather fetcher and print results.
	PrintSerial()
}