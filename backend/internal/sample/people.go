// Package sample makes up a small world, so a fresh start does not show empty
// pages. It is the same in every service: the same day gives the same trips.
package sample

import (
	"time"

	"latchkey/internal/contract"
)

func person(id, name, town, about string, host bool, year int, languages ...string) contract.Me {
	return contract.Me{Email: id + "@latchkey.test", Person: contract.Person{ID: "per_" + id, Name: name, Town: town, About: about, Host: host, Languages: languages, Since: time.Date(year, time.Month(1+len(name)%12), 1+len(town), 9, 0, 0, 0, time.UTC)}}
}

// People: everybody here is made up. The first three are for signing in.
func People() []contract.Me {
	return []contract.Me{
		person("sara", "Sara Alami", "Rabat", "Trains, books, and a window seat.", false, 2024, "Arabic", "French", "English"),
		person("youssef", "Youssef Tazi", "Marrakech", "I grew up in the house with the green door. My mother still waters the palms, and I look after four homes between the red city and the sea.", true, 2019, "Arabic", "French", "English"),
		person("adam", "Adam Berrada", "Casablanca", "Looks for waves and forgets his towel.", false, 2025, "Arabic", "English"),

		person("khadija", "Khadija Fassi", "Fes", "Fifteen years of repairing old tiles taught me patience. Ask me where to eat, I will draw you a map.", true, 2018, "Arabic", "French", "Spanish"),
		person("rachid", "Rachid Amghar", "Imlil", "Mountain guide in summer, soup cook in winter.", true, 2020, "Tamazight", "Arabic", "French", "English"),
		person("leila", "Leila Haddad", "Essaouira", "I painted the shutters myself. The wind repaints them every spring.", true, 2019, "Arabic", "French", "English"),
		person("omar", "Omar Bennis", "Casablanca", "Architect. I like quiet rooms and good light switches.", true, 2021, "Arabic", "French", "English"),
		person("nadia", "Nadia Chaoui", "Chefchaouen", "Weaver, gardener, and the person with the spare key.", true, 2020, "Arabic", "Spanish", "French"),
		person("brahim", "Brahim Ouali", "Merzouga", "Born in a tent, back in a tent. I know which dune has the best morning.", true, 2018, "Tamazight", "Arabic", "French", "English", "Spanish"),

		person("clara", "Clara Weiss", "Vienna", "", false, 2022, "German", "English"),
		person("mehdi", "Mehdi Idrissi", "Tangier", "", false, 2023, "Arabic", "French"),
		person("ines", "Inês Duarte", "Porto", "", false, 2023, "Portuguese", "English"),
		person("tom", "Tom Hughes", "Leeds", "", false, 2021, "English"),
		person("hanae", "Hanae Bouzid", "Oujda", "", false, 2022, "Arabic", "French"),
		person("marta", "Marta Ruiz", "Seville", "", false, 2020, "Spanish", "English"),
		person("jonas", "Jonas Lind", "Malmö", "", false, 2024, "Swedish", "English"),
		person("salma", "Salma Kettani", "Rabat", "", false, 2021, "Arabic", "French"),
		person("luc", "Luc Moreau", "Lyon", "", false, 2022, "French"),
		person("yuki", "Yuki Mori", "Kyoto", "", false, 2025, "Japanese", "English"),
		person("karim", "Karim Naciri", "Meknes", "", false, 2023, "Arabic", "French"),
		person("elena", "Elena Rossi", "Bologna", "", false, 2024, "Italian", "English"),
	}
}
