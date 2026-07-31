package service

import (
	"testing"

	"shanghai-food-agent/backend/internal/model"
)

func TestHaversineMeters(t *testing.T) {
	if got := HaversineMeters(JingAnTempleLatitude, JingAnTempleLongitude, JingAnTempleLatitude, JingAnTempleLongitude); got != 0 {
		t.Fatalf("same point distance = %v, want 0", got)
	}
	got := HaversineMeters(JingAnTempleLatitude, JingAnTempleLongitude, 31.225100, 121.442800)
	if got < 100 || got > 400 {
		t.Fatalf("unexpected nearby distance: %v", got)
	}
}

func TestRankRestaurantsFiltersCuisineAndLimit(t *testing.T) {
	rows := []model.Restaurant{
		{Name: "近处日料", Cuisine: "日料", Latitude: 31.225, Longitude: 121.445, Rating: 4.6, ReviewCount: 200},
		{Name: "远处日料", Cuisine: "日料", Latitude: 31.260, Longitude: 121.445, Rating: 5, ReviewCount: 500},
		{Name: "近处火锅", Cuisine: "火锅", Latitude: 31.224, Longitude: 121.446, Rating: 4.9, ReviewCount: 800},
	}
	result := rankRestaurants(rows, SearchInput{Cuisine: "日料", Latitude: JingAnTempleLatitude, Longitude: JingAnTempleLongitude, RadiusMeters: 2000, Limit: 5})
	if len(result) != 1 || result[0].Name != "近处日料" {
		t.Fatalf("unexpected rank result: %#v", result)
	}
}

func TestCanonicalCuisine(t *testing.T) {
	for input, want := range map[string]string{"推荐寿司": "日料", "火锅": "火锅", "上海菜": "本帮菜"} {
		if got := canonicalCuisine(input); got != want {
			t.Fatalf("canonicalCuisine(%q) = %q, want %q", input, got, want)
		}
	}
}
