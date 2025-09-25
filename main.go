package main

import (
	database "github.com/neight777/SteamPriceGrabber/database"
	networking "github.com/neight777/SteamPriceGrabber/networking"
	parsing "github.com/neight777/SteamPriceGrabber/parsing"
)

func main() {
	db := database.Get_db("skins")
	db.Exec("INSERT INTO weapon (price, gun, skin, statTrak, wear) VALUES (?, ?, ?, ?, ?)", 3.4, "SG 553", "Cobalt Quartz", 0, "Minimal Wear")
	for i := 0; i < len(networking.Collections_short); i++ {
		parsing.Dump_all_skins(networking.Collections_short[i], false, "tag_Rarity_Rare_Weapon")
	}
}
