package randomslugs_test

import (
	"math/rand"
	"testing"
)

func TestKebabCase(t *testing.T) {
	words := [2]string{"hello", "world"}
	slug := formatter(words[:], Kebab)

	if slug != "hello-world" {
		t.Errorf(`["hello", "world"] = %q, expected = %q`, slug, "hello-world")
	}
}

func TestCamelCase(t *testing.T) {
	words := [2]string{"hello", "world"}
	slug := formatter(words[:], Camel)

	if slug != "helloWorld" {
		t.Errorf(`["hello", "world"] = %q, expected = %q`, slug, "helloWorld")
	}
}
func TestTitleCase(t *testing.T) {
	words := [2]string{"hello", "world"}
	slug := formatter(words[:], Title)

	if slug != "Hello World" {
		t.Errorf(`["hello", "world"] = %q, expected = %q`, slug, "Hello World")
	}
}

func TestLowerCase(t *testing.T) {
	words := [2]string{"hello", "world"}
	slug := formatter(words[:], Lower)

	if slug != "hello world" {
		t.Errorf(`["hello", "world"] = %q, expected = %q`, slug, "hello world")
	}
}

func TestSentenceCase(t *testing.T) {
	words := [2]string{"hello", "world"}
	slug := formatter(words[:], Sentence)

	if slug != "Hello world" {
		t.Errorf(`["hello", "world"] = %q, expected = %q`, slug, "Hello world")
	}
}

func TestGetWordsByCategory_AllNouns(t *testing.T) {
	got := getWordsByCategory(Noun, nil)
	if len(got) == 0 {
		t.Errorf("expected some nouns, got none")
	}
}

func TestGetWordsByCategory_FilterCategory(t *testing.T) {
	got := getWordsByCategory(Noun, []string{"profession"})
	want := "accountant"
	found := false
	for _, w := range got {
		if w == want {
			found = true
		}
	}
	if !found {
		t.Errorf("expected %q in results, got %v", want, got)
	}
}

func TestGetDefaultPartsOfSpeech(t *testing.T) {
	parts := getDefaultPartsOfSpeech(3)

	if len(parts) != 3 {
		t.Errorf("expected length 3, got %d", len(parts))
	}
	if parts[2] != Noun {
		t.Errorf("expected last part to be noun, got %v", parts[2])
	}
}

func TestGenerateSlug(t *testing.T) {
	rand.Seed(1)
	categories := map[PartOfSpeech][]string{}
	slug := GenerateSlug(2, Kebab, categories)

	if slug == "" {
		t.Errorf("expected non-empty slug, got empty string")
	}
}

func TestTotalUniqueSlugs(t *testing.T) {
	categories := map[PartOfSpeech][]string{}
	got := TotalUniqueSlugs(2, categories)

	if got <= 0 {
		t.Errorf("expected positive number of slugs, got %d", got)
	}
}
