package parsing

import (
	json "encoding/json"
	fmt "fmt"
	"net/http"
	"slices"
	time "time"

	networking "github.com/neight777/SteamPriceGrabber/networking"
	// proxy "golang.org/x/net/proxy"
)

var proxies = []string{
	"103.147.246.77",
}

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

	// socks, err := proxy.SOCKS5("tcp" /*proxies[rand.Intn(0)]*/, "97.209.212.67:53281", nil, proxy.Direct)
	// if err != nil {
	// 	fmt.Println("proxy error")
	// }

	// tr := &http.Transport{Dial: socks.Dial}

	client := &http.Client{
		// Transport: tr,
	}

	start := 0
	quality := "tag_normal"
	if stattrak {
		quality = "tag_strange"
	}

	endpoint_footprint := "https://steamcommunity.com/market/search/render/?query=&start=%d&count=10&search_descriptions=0&sort_column=popular&sort_dir=desc&appid=730&category_730_ItemSet%%5B%%5D=%s&category_730_ProPlayer%%5B%%5D=any&category_730_StickerCapsule%%5B%%5D=any&category_730_Tournament%%5B%%5D=any&category_730_TournamentTeam%%5B%%5D=any&category_730_Type%%5B%%5D=any&category_730_Weapon%%5B%%5D=any&category_730_Quality%%5B%%5D=%s&category_730_Rarity%%5B%%5D=%s&norender=1"
	endpoint := fmt.Sprintf(endpoint_footprint, start, collection, quality, rarity)

	var info []string
	resp := networking.Get_request(endpoint, *client)
	data := Response_to_json(resp.Body)
	fmt.Println(resp.Status)

	for i := 0; i < len(data.Results); i++ {
		info = append(info, fmt.Sprintf("%s: %s\n", data.Results[i].Name, data.Results[i].SellPriceText))
	}
	start += 10                                      //first page already processed; change to start of next 10 items (next page)
	iterations := int(float64(data.TotalCount / 10)) //get number of pages from total skin count

	for i := 0; i < iterations; i++ {
		endpoint = fmt.Sprintf(endpoint_footprint, start, collection, quality, rarity)
		time.Sleep(10 * time.Second) //fuck rate limit
		resp = networking.Get_request(endpoint, *client)
		data = Response_to_json(resp.Body)
		fmt.Println(resp.Status)
		for j := 0; j < len(data.Results); j++ {
			info = append(info, fmt.Sprintf("%s: %s\n", data.Results[j].Name, data.Results[j].SellPriceText))
		}
		start += 10 //next page
	}

	idx := slices.Index(networking.Collections_short, collection)
	fmt.Println(networking.Collections_long[idx])
	fmt.Println(info)
}
