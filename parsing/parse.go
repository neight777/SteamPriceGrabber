package parsing

import (
	"bufio"
	json "encoding/json"
	fmt "fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	sql "database/sql"

	networking "github.com/neight777/SteamPriceGrabber/networking"
	proxy "golang.org/x/net/proxy"
)

func response_to_json(data string) networking.SteamResponse {
	bytes := []byte(data)
	var response networking.SteamResponse
	err := json.Unmarshal(bytes, &response)
	if err != nil {
		fmt.Println(err)
	}

	return response
}

func retry_request(endpoint string) networking.Data {
	socks, err := proxy.SOCKS5("tcp", "p.webshare.io:9999", nil, proxy.Direct)
	if err != nil {
		fmt.Println("proxy error")
	}

	tr := &http.Transport{Dial: socks.Dial}

	client := &http.Client{
		Transport: tr,
	}

	return networking.Get_request(endpoint, *client)
}

func Dump_all_skins(collection string, stattrak bool, rarity string, database *sql.DB) {
	if (strings.Compare(networking.Rarities_short[rarity], "consumer") == 0) && stattrak {
		return
	}

	socks, err := proxy.SOCKS5("tcp", "p.webshare.io:9999", nil, proxy.Direct)
	if err != nil {
		fmt.Println("proxy error")
	}

	tr := &http.Transport{Dial: socks.Dial}

	client := &http.Client{
		Transport: tr,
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
	data := response_to_json(resp.Body)
	for resp.Status != 200 {
		fmt.Println("shitty request: retrying")
		resp = retry_request(endpoint)
		data = response_to_json(resp.Body)
	}

	for i := 0; i < len(data.Results); i++ {
		info = append(info, fmt.Sprintf("%s: %s\n", data.Results[i].Name, data.Results[i].SellPriceText))
	}
	start += 10                                      //first page already processed; change to start of next 10 items (next page)
	iterations := int(float64(data.TotalCount / 10)) //get number of pages from total skin count

	for i := 0; i < iterations; i++ {
		endpoint = fmt.Sprintf(endpoint_footprint, start, collection, quality, rarity)
		resp = networking.Get_request(endpoint, *client)
		data = response_to_json(resp.Body)
		for resp.Status != 200 {
			fmt.Println("shitty request: retrying")
			resp = retry_request(endpoint)
			data = response_to_json(resp.Body)
		}
		for j := 0; j < len(data.Results); j++ {
			info = append(info, fmt.Sprintf("%s: %s\n", data.Results[j].Name, data.Results[j].SellPriceText))
		}
		start += 10 //next page
	}

	idx := slices.Index(networking.Collections_short, collection)
	collection_name := networking.Collections_long[idx]
	rarity_table := networking.Rarities_short[rarity]

	for i := 0; i < len(info); i++ {
		if strings.Contains(info[i], "★ StatTrak™") {
			continue
		}
		st := strings.Contains(info[i], "StatTrak™")
		if st {
			str := info[i]
			info[i] = strings.TrimPrefix(str, "StatTrak™ ")
		}
		reader := strings.NewReader(info[i])
		bufReader := bufio.NewReader(reader)
		gun, err := bufReader.ReadString('|')
		if err != nil {
			fmt.Println(err)
			return
		}
		info[i] = strings.TrimPrefix(info[i], gun+" ")
		gun = strings.TrimSuffix(gun, " |")
		reader = strings.NewReader(info[i])
		bufReader = bufio.NewReader(reader)
		skin, err := bufReader.ReadString(byte('('))
		if err != nil {
			fmt.Println(err)
			return
		}
		info[i] = strings.TrimPrefix(info[i], skin)
		skin = strings.TrimSuffix(skin, " (")
		reader = strings.NewReader(info[i])
		bufReader = bufio.NewReader(reader)
		wear, err := bufReader.ReadString(byte(')'))
		if err != nil {
			fmt.Println(err)
			return
		}
		info[i] = strings.TrimPrefix(info[i], wear)
		wear = strings.TrimSuffix(wear, ")")
		price := strings.TrimPrefix(info[i], ": $")
		price = strings.TrimSuffix(price, "\n")
		price = strings.Replace(price, ",", "", -1)
		price_decimal, err := strconv.ParseFloat(price, 64)
		if err != nil {
			fmt.Println(err)
			return
		}

		query := fmt.Sprintf(`
        INSERT INTO %s (price, gun, skin, statTrak, wear, collection_name) VALUES (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE price = VALUES(price)`, rarity_table)

		database.Exec(query, price_decimal, gun, skin, stattrak, wear, collection_name)
		if stattrak {
			fmt.Printf("Added: StatTrak™ %s %s $%.2f %s | %s | %s to db \n", gun, skin, price_decimal, wear, collection_name, rarity_table)
		} else {
			fmt.Printf("Added: %s %s $%.2f %s | %s | %s to db \n", gun, skin, price_decimal, wear, collection_name, rarity_table)
		}

	}
}
