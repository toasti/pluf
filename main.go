package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
)

// Do not hide T1 or T0 bases, because they're valuable
var categories = []string{"T2", "T3", "T4", "T5"}

type Item struct {
	Name     string `json:"name"`
	Grouping string `json:"grouping"`
	Base     string `json:"base"`
	Category string `json:"category"`
	Tier     int    `json:"tier"`
	League   string `json:"league"`
	Owned    bool   `json:"owned"`
	AltOwned bool   `json:"altOwned"`
	Retired  bool   `json:"retired"`
}

func main() {
	args := os.Args[1:]

	if len(args) != 1 {
		fmt.Println("ERROR: Wrong number of arguments! Only profile is expected.")
		os.Exit(1)
	}

	user, league, err := extractUserAndLeague(args[0])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("Querying for user %s in league %s\n", user, league)
	items, err := fetchItems(user, league)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	bases, err := extractCollectedBases(items)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(bases)
}

func extractUserAndLeague(profileUrl string) (string, string, error) {
	u, err := url.Parse(profileUrl)
	if err != nil {
		return "", "", err
	}

	if u.Host != "poeladder.com" {
		return "", "", fmt.Errorf("Wrong URL format, host %s is not poeladder.com", u.Host)
	}

	queryParams, _ := url.ParseQuery(u.RawQuery)
	user, ok := queryParams["user"]
	if !ok {
		return "", "", fmt.Errorf("Wrong URL format, missing 'user' query paramter")
	}

	league, ok := queryParams["ladderIdentifier"]
	if !ok {
		return "", "", fmt.Errorf("Wrong URL format, missing 'ladderIdentifier' query paramter")
	}

	return user[0], league[0], nil
}

func fetchItems(user string, league string) ([]Item, error) {
	url := fmt.Sprintf("https://poeladder.com/api/v1/users/%s/leagues/%s/filters?display=all", user, league)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("Error fetching items from poeladder.com: %s", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	var items []Item
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("Can not unmarshal JSON: %s", err)
	}

	return items, nil
}

func extractCollectedBases(items []Item) (string, error) {
	var collectedItems []Item
	bases := getItemsByBase(items)

	for _, item := range items {
		if !slices.Contains(categories, item.Category) {
			continue
		}
		if !item.Owned {
			continue
		}
		if item.Grouping == "Map" {
			continue
		}

		allCollected := true
		for _, baseItem := range bases[item.Base] {
			// If any other item in the same base is not owned we do not hide the base type
			if !baseItem.Owned {
				allCollected = false
			}
			// If any other item in the same base is not T2, T3, T4, T5 we do not hide the base type
			// TODO: expand categories to allow hiding more base types
			if !slices.Contains(categories, baseItem.Category) {
				allCollected = false
			}
		}
		if !allCollected {
			continue
		}

		collectedItems = append(collectedItems, item)
	}

	collectedBases := make([]string, 0)
	for _, c := range collectedItems {
		collectedBases = append(collectedBases, c.Base)
	}
	slices.Sort(collectedBases)
	collectedBases = slices.Compact(collectedBases)

	fmt.Printf("Found %v bases that are fully collected.\n", len(collectedBases))

	return strings.Join(collectedBases, ";"), nil
}

// creates a map of items by base type
func getItemsByBase(items []Item) map[string][]Item {
	bases := make(map[string][]Item)

	for _, item := range items {
		bases[item.Base] = append(bases[item.Base], item)
	}

	return bases
}
