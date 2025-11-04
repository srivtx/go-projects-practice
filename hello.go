package main

import (
	"fmt"
)

func say_hello() {
	fmt.Println("hello from go routine")
}

func main() {
	// go say_hello()
	// fmt.Println("hello from the main")
	// time.Sleep(time.Second)
	// main2()
	// main3()
	// calc_command()
	// say_hello()
	// run the clock in its own goroutine so it doesn't block the word counter
	// go get_time()
	// count_word_chunck()
	// wait for the user to press Enter before exiting so the clock keeps printing
	// fmt.Println("Press Enter to exit")
	// bufio.NewReader(os.Stdin).ReadString('\n')

	main4()
}
