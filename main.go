package main

import (
	networking "github.com/neight777/SteamPriceGrabber/networking"
	parsing "github.com/neight777/SteamPriceGrabber/parsing"
)

func main() {
	for i := 0; i < len(networking.Collections_short); i++ {
		parsing.Dump_all_skins(networking.Collections_short[i], false, "tag_Rarity_Rare_Weapon")
	}
}
