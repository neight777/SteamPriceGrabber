package parsing

import (
	"SteamPriceGrabber/networking"
	"encoding/json"
	"fmt"
	"time"
)

func Response_to_json(data string) networking.SteamResponse {
	bytes := []byte(data)
	var response networking.SteamResponse
	err := json.Unmarshal(bytes, &response)
	if err != nil {
		fmt.Println(err)
	}

	return response
}

func Dump_all_skins(collection string, stattrak bool, rarity string) {
	start := 0
	quality := "normal"
	if stattrak {
		quality = "tag_strange"
	}

	endpoint_footprint := "https://steamcommunity.com/market/search/render/?query=&start=%d&count=10&search_descriptions=0&sort_column=popular&sort_dir=desc&appid=730&category_730_ItemSet%%5B%%5D=%s&category_730_ProPlayer%%5B%%5D=any&category_730_StickerCapsule%%5B%%5D=any&category_730_Tournament%%5B%%5D=any&category_730_TournamentTeam%%5B%%5D=any&category_730_Type%%5B%%5D=any&category_730_Weapon%%5B%%5D=any&category_730_Quality%%5B%%5D=%s&category_730_Rarity%%5B%%5D=%s&norender=1"
	endpoint := fmt.Sprintf(endpoint_footprint, start, collection, quality, rarity)

	var info []string
	resp := networking.Get_request(endpoint)
	data := Response_to_json(resp.Body)

	for i := 0; i < len(data.Results); i++ {
		info = append(info, fmt.Sprintf("%s: %s\n", data.Results[i].Name, data.Results[i].SellPriceText))
	}
	start += 10
	iterations := int(float64(data.TotalCount / 10))

	for i := 0; i < iterations; i++ {
		endpoint = fmt.Sprintf(endpoint_footprint, start, collection, quality, rarity)
		time.Sleep(10 * time.Second) //fuck rate limit
		resp = networking.Get_request(endpoint)
		data = Response_to_json(resp.Body)
		for j := 0; j < len(data.Results); j++ {
			info = append(info, fmt.Sprintf("%s: %s\n", data.Results[j].Name, data.Results[j].SellPriceText))
		}
		start += 10
	}

	fmt.Println(collection)
	fmt.Println(info)
}
