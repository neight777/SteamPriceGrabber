package main

import (
	fmt "fmt"

	networking "github.com/neight777/SteamPriceGrabber/networking"
)

func main() {
	for i := 0; i < len(networking.Collections_long); i++ {
		fmt.Printf("%s: %s\n", networking.Collections_long[i], networking.Collections_short[i])
	}
}
