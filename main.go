package main

import (
	networking "SteamPriceGrabber/networking"
	parsing "SteamPriceGrabber/parsing"
)

func main() {
	for i := 0; i < len(networking.Collections_short); i++ {
		parsing.Dump_all_skins(networking.Collections_short[i], false, "tag_Rarity_Common_Weapon")
	}
}
