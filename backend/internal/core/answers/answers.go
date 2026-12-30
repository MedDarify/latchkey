// Package answers replies to questions the page of a home already answers, so a
// guest does not have to wait for the host. When it is not sure it says nothing.
package answers

import (
	"fmt"
	"slices"
	"strings"

	"latchkey/internal/contract"
)

type topic struct {
	words []string
	say   func(h contract.Home) string
}

func perk(code, yes, no string) func(contract.Home) string {
	return func(h contract.Home) string {
		if slices.Contains(h.Perks, code) {
			return yes
		}
		return no
	}
}

var topics = []topic{
	{[]string{"wifi", "wi-fi", "internet"}, func(h contract.Home) string {
		if h.Facts.Wifi == 0 {
			return "There is no wifi in this home."
		}
		use := "enough for mail and messages"
		if h.Facts.Wifi >= 40 {
			use = "enough for video calls"
		}
		return fmt.Sprintf("The wifi was measured at %d Mbps, %s.", h.Facts.Wifi, use)
	}},
	{[]string{"noise", "noisy", "quiet", "loud"}, func(h contract.Home) string {
		if h.Facts.Noise == 0 {
			return ""
		}
		like := "like a quiet library"
		if h.Facts.Noise > 40 {
			like = "like a street with some cars"
		} else if h.Facts.Noise > 32 {
			like = "like a fridge in the next room"
		}
		return fmt.Sprintf("At night it is about %d dB inside, %s.", h.Facts.Noise, like)
	}},
	{[]string{"stairs", "steps", "elevator", "lift", "wheelchair"}, func(h contract.Home) string {
		if h.Facts.Steps == 0 {
			return "There are no steps from the street to the door."
		}
		return fmt.Sprintf("There are %d steps from the street to the door.", h.Facts.Steps)
	}},
	{[]string{"parking", "park", "car"}, perk("PARKING", "Yes, you can park at the home.", "There is no parking at the home itself.")},
	{[]string{"pool", "swim"}, perk("POOL", "Yes, there is a pool.", "There is no pool.")},
	{[]string{"kitchen", "cook"}, perk("KITCHEN", "Yes, there is a kitchen you can use.", "There is no kitchen for guests.")},
	{[]string{"dog", "cat", "pet", "pets"}, perk("PETS", "Yes, pets are welcome.", "Pets cannot stay here.")},
	{[]string{"breakfast"}, perk("BREAKFAST", "Yes, breakfast is included.", "Breakfast is not included.")},
	{[]string{"heating", "heater", "cold"}, perk("HEATING", "Yes, the home has heating.", "There is no heating, only blankets.")},
	{[]string{"air conditioning", "aircon", "hot"}, perk("AIRCON", "Yes, there is air conditioning.", "There is no air conditioning.")},
	{[]string{"washer", "washing machine", "laundry"}, perk("WASHER", "Yes, there is a washing machine.", "There is no washing machine.")},
	{[]string{"check in", "check-in", "arrive", "arrival"}, func(contract.Home) string { return "You can arrive from 15:00. Your key works from that moment." }},
	{[]string{"check out", "check-out", "leave", "checkout"}, func(contract.Home) string { return "Please leave before 11:00 on the last day." }},
	{[]string{"cancel", "refund", "money back"}, func(h contract.Home) string {
		return map[string]string{"FLEXIBLE": "You get everything back until 1 day before you arrive.", "MEDIUM": "You get everything back until 5 days before you arrive, and half after that.", "FIRM": "You get everything back until 14 days before you arrive, and half until 7 days before."}[string(h.Policy)]
	}},
}

// To answers a question, or gives back an empty text.
func To(question string, h contract.Home) string {
	q := " " + strings.NewReplacer("?", " ", ".", " ", ",", " ", "!", " ").Replace(strings.ToLower(question)) + " "
	out := []string{}
	for _, t := range topics {
		if slices.ContainsFunc(t.words, func(w string) bool { return strings.Contains(q, " "+w+" ") }) {
			if s := t.say(h); s != "" {
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 || len(out) > 3 {
		return ""
	}
	return strings.Join(out, " ")
}
