package randomslugs

import (
	"strings"
	"unicode"
)

func formatter(arr []string, format Case) string {
	switch format {
	case Kebab:
		return strings.ToLower(strings.Join(arr, "-"))
	case Camel:
		for i := range arr {
			if i != 0 {
				chars := []rune(arr[i])
				chars[0] = unicode.ToUpper(chars[0])
				arr[i] = string(chars)

			}
		}
		return strings.Join(arr, "")

	case Title:
		for i := range arr {
			chars := []rune(arr[i])
			chars[0] = unicode.ToUpper(chars[0])
			arr[i] = string(chars)
		}
		return strings.Join(arr, " ")
	case Lower:
		return strings.ToLower(strings.Join(arr, " "))
	case Sentence:
		chars := []rune(arr[0])
		chars[0] = unicode.ToUpper(chars[0])
		arr[0] = string(chars)
		return strings.Join(arr, " ")
	default:
		return strings.Join(arr, " ")
	}
}

func getWordsByCategory(pos PartOfSpeech, categories []string) []string {
	var source []Word
	if pos == Noun {
		source = Words.Noun
	} else {
		source = Words.Adjective
	}

	if len(categories) == 0 {
		result := make([]string, len(source))
		for i, w := range source {
			result[i] = w.Word
		}
		return result
	}

	var result []string
	for _, w := range source {
		for _, c := range categories {
			for _, wc := range w.Category {
				if c == wc {
					result = append(result, w.Word)
				}
			}
		}
	}
	return result
}

func getDefaultPartsOfSpeech(length int) []PartOfSpeech {
	parts := make([]PartOfSpeech, 0, length)
	for i := 0; i < length-1; i++ {
		parts = append(parts, Adjective)
	}
	parts = append(parts, Noun)
	return parts
}
