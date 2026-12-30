package sample

import (
	"fmt"
	"strings"

	"latchkey/internal/contract"
	"latchkey/internal/core/price"
	"latchkey/internal/core/refund"
	"latchkey/internal/day"
)

type home struct {
	slug, host, title, kind, place, area string
	lat, lng                             float64
	guests, rooms, beds, baths           int
	base, weekend, cleaning, min         int // MAD
	policy                               refund.Policy
	ask                                  bool
	wifi, noise, steps                   int
	desk                                 bool
	walks                                string // "Jemaa el-Fna 6, Bahia Palace 4"
	perks                                string
	about                                string
	photos                               [5]string
}

var all = []home{
	{"green-door", "youssef", "Riad with the green door", "RIAD", "Marrakech", "Mouassine", 31.6306, -7.9889, 6, 3, 4, 3, 1450, 1650, 220, 2, refund.Medium, false, 62, 29, 3, true, "Jemaa el-Fna 7, Mouassine fountain 2, Le Jardin Secret 3", "POOL AIRCON TERRACE BREAKFAST GARDEN",
		"From the lane you only see a wall. Then the green door opens, and there are palms, white and black tiles, and a small pool that stays cool even in August.\n\nThe three bedrooms are on the first floor, around the courtyard. Breakfast is on the roof when the sun is kind, and under the palms when it is not. Fatima comes in the morning and makes msemen; tell her the evening before if you want to sleep longer.",
		[5]string{"Courtyard with palms and a tall green door", "The pool and the sofa in the courtyard", "Lanterns beside the pool", "White gallery on the first floor", "Bedroom with a view of the garden"}},
	{"red-courtyard", "khadija", "Red courtyard with a pool", "RIAD", "Marrakech", "Kasbah", 31.6168, -7.9885, 8, 4, 5, 4, 1800, 2100, 260, 2, refund.Firm, false, 48, 31, 5, false, "Saadian Tombs 3, Bahia Palace 9, Jemaa el-Fna 12", "POOL AIRCON FIREPLACE TERRACE BREAKFAST GARDEN",
		"Everything here is the colour of the city: the walls, the floor of the terrace, the light at six o'clock. The pool is in the middle of the courtyard and gets the sun until four.\n\nIn winter we light the fire in the long room. There are board games in the chest, and a book of recipes that guests keep adding to.",
		[5]string{"Red courtyard with a pool and palms", "Loungers beside the blue pool", "Corridor with orange walls and lamps", "Long room with a fireplace", "Pomegranate flowers in the courtyard"}},
	{"white-arches", "khadija", "White arches in the palm grove", "HOUSE", "Marrakech", "Palmeraie", 31.6680, -7.9600, 10, 5, 7, 5, 2900, 3400, 400, 2, refund.Firm, true, 85, 26, 0, true, "Palmeraie path 1, Bus to the old town 6", "POOL PARKING KITCHEN AIRCON WASHER TERRACE GARDEN CRIB",
		"A large white house around a long pool, twenty minutes from the noise of the old town. No steps anywhere, wide doors, and shade from morning to evening.\n\nGood for two families or a small team. There is a real kitchen, and a cook who comes if you ask two days before.",
		[5]string{"White house with palms at dusk", "The long pool in the evening", "Arches and the covered pool", "Garden sofa behind white curtains", "Bedroom with dark blue walls"}},
	{"pink-door", "youssef", "Small house with the pink wall", "HOUSE", "Marrakech", "Riad Zitoun", 31.6228, -7.9830, 3, 1, 2, 1, 680, 790, 120, 2, refund.Flexible, false, 54, 34, 11, true, "Bahia Palace 2, Jemaa el-Fna 6, Mellah market 4", "KITCHEN AIRCON TERRACE WASHER",
		"A house for two, or two and a child. One room on each floor, and a roof with a view over the whole old town to the mountains.\n\nThe kitchen is small and complete. The market is four minutes away; go before ten, when the mint is still wet.",
		[5]string{"Pink wall with a carved door and a cactus", "Roof terrace with red walls", "The old town and the mountains from the roof", "Corner to read in", "Tiled canopy above the entrance"}},
	{"orange-trees", "youssef", "Riad of the orange trees", "RIAD", "Marrakech", "Bab Doukkala", 31.6333, -7.9965, 5, 2, 3, 2, 1150, 1290, 180, 2, refund.Medium, false, 71, 27, 2, true, "Bab Doukkala market 3, Majorelle Garden 14, Jemaa el-Fna 13", "AIRCON HEATING TERRACE BREAKFAST GARDEN HAMMAM",
		"Four orange trees, one fountain, and a quiet that surprises everybody who walks in from the market. You may eat the oranges. In March the whole house smells of flowers.\n\nThe hammam is heated on Fridays, and on other days if you ask in the morning.",
		[5]string{"Courtyard with orange trees and white curtains", "Carved door at night", "Pink arch with long curtains", "The courtyard and its trees from above", "Two chairs under the arches"}},

	{"blue-tiles", "khadija", "Dar with the blue tiles", "RIAD", "Fes", "Talaa Kebira", 34.0639, -4.9790, 4, 2, 3, 2, 820, 890, 140, 2, refund.Medium, false, 46, 28, 14, true, "Bou Inania 3, Blue Gate 5, Tanneries 12", "HEATING TERRACE BREAKFAST GARDEN",
		"I repaired this house for three years, tile by tile. The blue ones by the door are from 1890, the ones in the bathroom are mine. See if you can tell.\n\nThe street is too narrow for cars, so the loudest thing at night is the olive tree.",
		[5]string{"Blue tiles and an olive tree in a red pot", "White sitting room with a lantern", "Tiles with stars, seen from close", "Gallery with tall windows", "Wall with old portraits"}},
	{"green-windows", "khadija", "House with the green windows", "RIAD", "Fes", "Batha", 34.0612, -4.9820, 9, 4, 6, 4, 1600, 1750, 250, 2, refund.Medium, false, 58, 30, 6, false, "Batha Museum 2, Blue Gate 5, Mellah 13", "POOL AIRCON HEATING TERRACE BREAKFAST GARDEN HAMMAM",
		"Three tall green windows look at a marble fountain. Behind them is the room where everybody ends up in the evening.\n\nThe pool on the roof terrace is small and cold, which is exactly right in July.",
		[5]string{"Green windows and a marble fountain", "Roof terrace with loungers and a pool", "The courtyard from the first floor", "Carved wood beside a golden tile wall", "Doors behind the palms"}},
	{"white-fountain", "khadija", "White courtyard with a fountain", "RIAD", "Fes", "Ziat", 34.0588, -4.9742, 7, 3, 5, 3, 1250, 1350, 200, 2, refund.Flexible, false, 39, 25, 9, false, "Bab Ftouh 8, Andalusian Mosque 10, Al-Attarine 14", "AIRCON HEATING BREAKFAST GARDEN CRIB",
		"The brightest house in the old town: white plaster, white marble, and one fountain that we turn off at ten so you can sleep.\n\nDinner is possible. My aunt cooks for eight as easily as for two.",
		[5]string{"White courtyard with a fountain", "Tables laid in the tiled hall", "Garden door between banana leaves", "Bougainvillea beside a curtain", "Bedroom with a large bed"}},

	{"blue-steps", "nadia", "Blue steps, blue door", "HOUSE", "Chefchaouen", "El Asri", 35.1697, -5.2612, 4, 2, 2, 1, 560, 640, 100, 1, refund.Flexible, false, 34, 24, 38, false, "Uta el-Hammam square 5, Ras el-Maa spring 6", "KITCHEN HEATING TERRACE",
		"You walk up thirty-eight blue steps and then you are home. I count them for you now so nobody is angry later.\n\nTwo bedrooms, a stove, thick blankets, and flower pots that I water every morning at eight. I am quiet.",
		[5]string{"Blue steps with plants and a pale door", "The lane in front of the house", "Flower pots on a blue wall", "Stairs with painted tiles", "Bedroom in white and blue"}},
	{"orange-tree", "nadia", "House behind the orange tree", "HOUSE", "Chefchaouen", "Souika", 35.1686, -5.2627, 5, 2, 4, 1, 620, 700, 110, 2, refund.Medium, false, 41, 27, 21, true, "Uta el-Hammam square 2, Kasbah 3", "KITCHEN HEATING WASHER BREAKFAST",
		"The tree is older than the house and gives fruit from December to April. From the street it hides the windows, so you can leave them open.\n\nThere is a loom on the ground floor. If you see me working, come in.",
		[5]string{"Orange tree against a blue house", "Lane with carpets and flower pots", "The blue town in the evening light", "Blue lane with arches", "Room with a large window"}},
	{"blue-view", "nadia", "Room above the blue town", "HOUSE", "Chefchaouen", "Bab Onsar", 35.1712, -5.2598, 2, 1, 1, 1, 480, 560, 80, 1, refund.Flexible, false, 28, 22, 54, false, "Spanish Mosque path 4, Ras el-Maa spring 3", "HEATING TERRACE BREAKFAST PETS",
		"One room, one terrace, and the whole town below you. In the evening it turns from blue to violet to dark, and it takes about twenty minutes.\n\nDogs are welcome. Mine is called Zitoun and will come to say hello.",
		[5]string{"The blue town and its hill", "The town behind branches in the evening", "Blue house with baskets", "Steps with rugs and pictures", "Window with thin curtains"}},

	{"blue-shutters", "leila", "White walls, blue shutters", "HOUSE", "Essaouira", "Medina", 31.5132, -9.7695, 4, 2, 3, 2, 890, 1020, 150, 2, refund.Medium, false, 76, 30, 8, true, "Fishing port 5, Beach 6, Moulay Hassan square 3", "KITCHEN HEATING TERRACE WASHER",
		"Thick white walls, a table for six, and shutters that keep the wind outside where it belongs. The boats come in at about four; go and buy your dinner from them.\n\nThere is a real desk with a real chair, in case the holiday has to pay for itself.",
		[5]string{"Street with blue shutters and a tower", "White kitchen with arches", "Blue boats in the port", "Desk below a painting of the sea", "Bedroom with shutters"}},
	{"sea-wall", "youssef", "On the sea wall", "HOUSE", "Essaouira", "Sqala", 31.5146, -9.7704, 5, 2, 3, 2, 1190, 1380, 180, 2, refund.Medium, true, 66, 37, 19, true, "Sqala walls 1, Fishing port 7, Beach 9", "SEA_VIEW KITCHEN HEATING TERRACE",
		"The house stands on the old wall, and the ocean stands right in front of it. You hear the waves all night; some people love it, and some people buy ear plugs. We have ear plugs.\n\nI like to know who is coming, so I answer every request myself, usually within the hour.",
		[5]string{"The sea wall at sunset", "Window above the waves", "The old port tower in the evening", "Seat with a view of the ocean", "Bedroom with thin curtains"}},
	{"sea-loft", "leila", "Loft with tall windows", "FLAT", "Essaouira", "Quartier des Dunes", 31.5012, -9.7565, 6, 3, 4, 2, 980, 1120, 170, 3, refund.Firm, false, 94, 28, 0, true, "Beach 3, Kite school 4, Old town 18", "SEA_VIEW KITCHEN PARKING WASHER HEATING CRIB",
		"Seven metres from floor to ceiling, and light from three sides. The lift goes to the door, there are no steps at all, and boards can stay in the garage.\n\nFrom the upper floor you see the kites before the kites see you.",
		[5]string{"Balcony inside a room with tall windows", "The large window and the lamp", "View down into the living room", "Living room with white walls", "Boats below the old port tower"}},

	{"surf-house", "leila", "Surf house by the ramp", "HOUSE", "Taghazout", "Village", 30.5453, -9.7099, 8, 3, 7, 2, 760, 860, 150, 2, refund.Medium, false, 57, 39, 12, true, "Beach 1, Anchor Point 14, Board repair 2", "SEA_VIEW KITCHEN TERRACE WASHER",
		"Seven beds, eight hooks for wetsuits, and a wall for boards. In the evening everybody is on the roof talking about the same wave.\n\nIt is lively until eleven and quiet after that. If you go to bed at nine, take the room at the back.",
		[5]string{"Surfboards in front of a pink wall", "The village and its beach", "A row of boards in the sun", "High room with a loft and a ladder", "Surfer looking at a wave"}},
	{"boat-beach", "leila", "White house at the boat beach", "HOUSE", "Taghazout", "Boat beach", 30.5441, -9.7089, 4, 2, 2, 1, 690, 780, 120, 2, refund.Flexible, false, 44, 35, 16, false, "Boat beach 1, Fish grill 1, Panorama Beach 8", "SEA_VIEW KITCHEN TERRACE BREAKFAST",
		"You open the door and the boats are there. The fishermen leave at five, very quietly for people with engines.\n\nTwo bedrooms, one long balcony, and mint tea that Aziz from the café brings up if you wave.",
		[5]string{"White house beside the blue boats", "Path with flower pots", "Tea with a view of the beach", "Evening waves and palms", "Bedroom with grey curtains"}},
	{"reed-roof", "leila", "Terrace with the reed roof", "HOUSE", "Taghazout", "Tamraght", 30.5160, -9.6815, 7, 3, 4, 3, 1080, 1220, 190, 3, refund.Medium, false, 82, 29, 4, true, "Banana Beach 9, Yoga hall 3, Bus to Agadir 5", "KITCHEN PARKING AIRCON TERRACE WASHER GARDEN CRIB",
		"The terrace is larger than the house. There is a long sofa, a long table, a roof of reeds, and a hammock that is always taken.\n\nTamraght is the calm neighbour of Taghazout. Same waves, fewer scooters.",
		[5]string{"Covered terrace with sofas", "Long bench with a garden view", "Two chairs with woven backs", "The village in pink evening light", "Bedroom with a small sofa"}},

	{"stone-house", "rachid", "Stone house under Toubkal", "HOUSE", "Imlil", "Aroumd", 31.1262, -7.9215, 6, 3, 6, 2, 540, 590, 90, 1, refund.Flexible, false, 18, 21, 27, false, "Start of the Toubkal path 5, Imlil village 35", "HEATING FIREPLACE BREAKFAST TERRACE",
		"At 1,900 metres the evening comes early, and so does the soup. The walls are eighty centimetres thick. The mule carries your bags from Imlil; you carry the water.\n\nI can guide you to the top, or to a waterfall if the top can wait.",
		[5]string{"Village on the mountain side at sunset", "Teapot and a green valley", "Stone arch and a red sofa", "Warm room with cushions", "Snow above the valley"}},
	{"valley-house", "rachid", "House in the walnut valley", "HOUSE", "Imlil", "Tamatert", 31.1398, -7.9082, 5, 2, 4, 1, 490, 540, 80, 1, refund.Flexible, false, 26, 23, 15, true, "Tamatert pass 25, Imlil village 20", "KITCHEN HEATING FIREPLACE BREAKFAST PARKING PETS",
		"Walnut trees in front, snow behind, and a stone table where lunch becomes dinner. You can drive to the door, which is rare up here.\n\nMy wife Itto teaches how to make a tajine on Wednesdays. The secret is to stop opening the lid.",
		[5]string{"Houses on a green mountain side", "Stone table in the courtyard", "Willow and snowy mountains", "Tajines on the fire", "The valley in winter"}},

	{"fire-cabin", "nadia", "Cabin with the big fireplace", "CABIN", "Ifrane", "Cedar forest", 33.4275, -5.1722, 6, 3, 4, 2, 1240, 1520, 200, 2, refund.Medium, false, 52, 20, 2, true, "Forest path 1, Monkeys of the cedar forest 12", "KITCHEN PARKING HEATING FIREPLACE WASHER PETS",
		"Wood is stacked by the door, and the fireplace is taller than most guests. When it snows, the road is open again by ten.\n\nThe macaques live twelve minutes away. Please do not feed them, whatever they tell you.",
		[5]string{"Living room with a stone fireplace", "Wooden room with a fire and leather sofa", "Bedroom under the roof", "Kitchen table by the window", "Window seat in the snow"}},
	{"glass-cabin", "nadia", "Glass front, cedar back", "CABIN", "Ifrane", "Lake Dayet Aoua", 33.6530, -5.0290, 5, 2, 3, 2, 1380, 1690, 210, 2, refund.Medium, false, 73, 19, 0, true, "Lake 4, Boat hire 6", "KITCHEN PARKING HEATING FIREPLACE TERRACE CRIB",
		"One side is all glass and looks at the forest. The other side is all cedar and smells of it. No steps, a wood stove, and a kitchen for people who really cook.\n\nThe lake is four minutes away. Herons in the morning, frogs in the evening.",
		[5]string{"Room with a large triangle window", "Open kitchen and living room", "Stove between two windows", "Bedroom with a wooden wall", "Stove corner with string lights"}},

	{"dune-camp", "brahim", "Camp at the first dune", "CAMP", "Merzouga", "Erg Chebbi", 31.0990, -3.9870, 12, 6, 12, 6, 1320, 1480, 0, 1, refund.Medium, false, 12, 18, 0, false, "First dune 1, Camels 2", "BREAKFAST TERRACE HEATING PETS",
		"Six white tents with real beds, real showers and hot water. Dinner is at the fire, then Hamid plays until the last person stops asking for one more.\n\nClimb the dune at six in the morning. You will complain on the way up and thank me on the way down.",
		[5]string{"White tents in front of the dunes", "Tent in the evening light", "Camp between palms", "Four people around a fire", "The camp under the stars"}},
	{"quiet-camp", "brahim", "Two tents, no neighbours", "CAMP", "Merzouga", "Hassilabied", 31.1380, -4.0050, 4, 2, 4, 1, 940, 1040, 0, 1, refund.Flexible, false, 0, 15, 0, false, "Dunes 2, Village 20", "BREAKFAST PETS",
		"There is no wifi, no lamp on the horizon and nobody else. Two tents, one fire, and more stars than you remember.\n\nWe bring you by camel or by car, and we come back when you wave the flag. People wave it later than they planned.",
		[5]string{"Tent in front of the dunes", "Row of tents in the wide desert", "Camels crossing the dunes", "Stars above the desert", "Camels on the top of a dune"}},

	{"morning-flat", "omar", "Flat with the morning sun", "FLAT", "Casablanca", "Gauthier", 33.5884, -7.6322, 4, 2, 2, 1, 720, 690, 130, 2, refund.Flexible, false, 210, 33, 0, true, "Tram 4, Arab League Park 7, Villa des Arts 6", "KITCHEN AIRCON WASHER HEATING CRIB",
		"The sun comes in at seven and stays until two. After that the café downstairs takes over.\n\nFast fibre, a large desk, a second screen in the cupboard. The lift is slow and polite.",
		[5]string{"Living room in the morning sun", "Desk by a corner window", "Bright room with a round mirror", "Living room and open kitchen", "Bedroom with dark wood"}},
	{"sea-tower", "omar", "High up at the Corniche", "FLAT", "Casablanca", "Ain Diab", 33.5925, -7.6790, 6, 3, 4, 2, 1420, 1590, 210, 2, refund.Medium, false, 180, 31, 0, true, "Corniche 3, Tram 6, Morocco Mall 25", "SEA_VIEW POOL KITCHEN PARKING AIRCON WASHER",
		"Fourteenth floor, ocean on one side and the city on the other. You can see the minaret of Hassan II from the shower, which nobody planned.\n\nThe pool is on the ground floor and open from eight to eight.",
		[5]string{"Living room with a wide window", "Long room with a corner sofa", "Bedroom above the city", "Balcony door and a yellow sofa", "Bedroom with a writing corner"}},
	{"quiet-flat", "omar", "The quiet flat in Maarif", "FLAT", "Casablanca", "Maarif", 33.5740, -7.6380, 3, 1, 2, 1, 590, 560, 100, 3, refund.Medium, false, 160, 24, 22, true, "Twin Center 5, Tram 8, Maarif market 6", "KITCHEN AIRCON WASHER HEATING",
		"I made this flat for myself, and I need silence to draw. Double glass, thick curtains, doors that close without a sound.\n\nSecond floor, twenty-two steps, no lift. The bakery at the corner opens at six.",
		[5]string{"Grey sofa below three pictures", "Living room with a desk", "Bedroom with a picture", "Reading chair by the window", "Bedroom with a marble wall"}},
}

func find(slug string) home {
	for _, h := range all {
		if h.slug == slug {
			return h
		}
	}
	panic("no home " + slug)
}

func (h home) id() string { return "hom_" + strings.ReplaceAll(h.slug, "-", "_") }

func (h home) rule(today day.Day) price.Rule {
	r := price.Rule{Base: h.base * 100, Weekend: h.weekend * 100, Cleaning: h.cleaning * 100, MinNights: h.min, Special: map[day.Day]int{}}
	if h.wifi%3 == 0 { // some hosts already set their own prices
		for _, d := range today.Add(24).Nights(today.Add(27)) {
			r.Special[d] = (h.base*125/100 + 5) / 10 * 1000
		}
	}
	return r
}

func (h home) contract(today day.Day) contract.Home {
	c := contract.Home{ID: h.id(), HostID: "per_" + h.host, Title: h.title, Kind: h.kind, Place: h.place, Area: h.area, Lat: h.lat, Lng: h.lng, Guests: h.guests, Bedrooms: h.rooms, Beds: h.beds, Baths: h.baths, About: h.about,
		Perks: strings.Fields(h.perks), Price: h.rule(today), Policy: h.policy, Ask: h.ask, Live: true,
		Facts: contract.Facts{Wifi: h.wifi, Noise: h.noise, Steps: h.steps, Desk: h.desk, Walks: []contract.Walk{}}}
	for i, alt := range h.photos {
		c.Photos = append(c.Photos, contract.Photo{URL: fmt.Sprintf("/homes/%s-%d.webp", h.slug, i+1), Alt: alt})
	}
	for w := range strings.SplitSeq(h.walks, ", ") {
		at := strings.LastIndex(w, " ")
		var minutes int
		_, _ = fmt.Sscan(w[at+1:], &minutes)
		c.Facts.Walks = append(c.Facts.Walks, contract.Walk{To: w[:at], Minutes: minutes})
	}
	return c
}

// Homes as they are on a given day.
func Homes(today day.Day) []contract.Home {
	out := make([]contract.Home, len(all))
	for i, h := range all {
		out[i] = h.contract(today)
	}
	return out
}

// Guide is the way to the door of a home.
func Guide(h contract.Home) contract.Guide {
	slug := strings.TrimPrefix(h.Photos[0].URL, "/homes/")
	slug = slug[:strings.LastIndex(slug, "-")]
	g := contract.Guide{Address: fmt.Sprintf("%d, %s, %s", 7+len(h.Title), h.Area, h.Place), Phone: "+212 500 000 0" + fmt.Sprint(10+len(slug)), Steps: []string{
		"A taxi can bring you to the edge of " + h.Area + ". Say the name of the home, the drivers know it.",
		"Look for " + strings.ToLower(h.Photos[0].Alt[:1]) + h.Photos[0].Alt[1:] + ".",
		"Hold your phone near the lock, or type the code. The lamp turns green.",
	}}
	switch h.Kind {
	case "CAMP":
		g.Steps = []string{"Leave the car at the last house in " + h.Area + ". Brahim's cousin watches it.", "Somebody waits for you there from 15:00, with a car or two camels.", "Your tent has a small lock at the zip. Hold your phone near it, or type the code."}
	case "FLAT":
		g.Steps = []string{"The street door is open from 7:00 to 21:00. After that the code opens it too.", "Take the lift, or the stairs if there is none. The name of the home is on the door.", "Hold your phone near the lock, or type the code. The lamp turns green."}
	}
	if h.Facts.Wifi > 0 {
		g.Wifi, g.Pass = "latchkey-"+slug, "mint-tea-"+fmt.Sprint(100+len(h.Title)*7)
	}
	return g
}
