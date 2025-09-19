package main

import (
	"fmt"
	"github.com/nickrucinski/randomslugs"
)

func main() {
	// Generate a slug with three words in kabab case
	categories := map[randomslugs.PartOfSpeech][]string{}
	fmt.Println("Slug:", randomslugs.GenerateSlug(3, randomslugs.Kebab, categories))

	// Generate a unique slug given a set of existing names
	categories = map[randomslugs.PartOfSpeech][]string{}
	used := []string{"happy-dog", "sleepy-cat"}

	slug := randomslugs.GenerateUniqueSlug(3, randomslugs.Kebab, categories, used)
	fmt.Println("Unique Slug: ", slug)

	// Generate using specific categories
	categories = map[randomslugs.PartOfSpeech][]string{
		randomslugs.Adjective: {"color"},
		randomslugs.Noun:      {"animals"},
	}
	fmt.Println("Slug:", randomslugs.GenerateSlug(2, randomslugs.Kebab, categories))

	// The number of unique slugs for a given configuration
	fmt.Println("Possible slugs:", randomslugs.TotalUniqueSlugs(3, categories))
}
