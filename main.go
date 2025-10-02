package main

import (
	database "github.com/neight777/SteamPriceGrabber/database"
	networking "github.com/neight777/SteamPriceGrabber/networking"
	parsing "github.com/neight777/SteamPriceGrabber/parsing"
)

func main() {
	db := database.Get_db("skins")
	for i := 0; i < len(networking.Collections_short); i++ {
		parsing.Dump_all_skins(networking.Collections_short[i], false, "tag_Rarity_Ancient_Weapon", db)
	}
}
