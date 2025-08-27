package cryptography

import (
	"errors"
	"fmt"
	"strings"
)

type substitutionCypher struct {
	key        map[rune]rune
	reverseKey map[rune]rune
}

func NewSubstitutionCypherFromMap(key map[rune]rune) (substitutionCypher, error) {

	reverseKeyMap := map[rune]rune{}

	for k, v := range key {
		if other, found := reverseKeyMap[v]; !found {
			reverseKeyMap[v] = k
		} else {
			return substitutionCypher{}, fmt.Errorf("the character %c is mapped to from multiple characters %c and %c", v, k, other)
		}
	}

	return substitutionCypher{key: key, reverseKey: reverseKeyMap}, nil
}

// This function creates a substitution cypher for the english language from given string.
// First 26 chars replace the lower case letters.
// The next 26 chars replace the upper case letters.
func NewEnglishSubstitutionCypher(key string) (substitutionCypher, error) {
	keyMap := map[rune]rune{}
	runes := []rune(key)
	if len(runes) != 52 {
		return substitutionCypher{}, errors.New("the key is of the wrong length")
	}
	index := 0
	for ch := 'a'; ch <= 'z'; ch++ {
		if _, found := keyMap[rune(ch)]; !found {
			keyMap[ch] = runes[index]
		} else {
			return substitutionCypher{}, fmt.Errorf("found a repeated character %c", rune(ch))
		}
		index++
	}
	for ch := 'A'; ch <= 'Z'; ch++ {
		if _, found := keyMap[rune(ch)]; !found {
			keyMap[ch] = runes[index]
		} else {
			return substitutionCypher{}, fmt.Errorf("found a repeated character %c", rune(ch))
		}
		index++
	}
	return NewSubstitutionCypherFromMap(keyMap)

}

func (cypher *substitutionCypher) Encrypt(str string) string {
	strBuilder := strings.Builder{}

	for _, char := range str {
		if rep, ok := cypher.key[char]; ok {
			strBuilder.WriteRune(rep)
		} else {
			strBuilder.WriteRune(char)
		}

	}
	return strBuilder.String()
}

func (cypher *substitutionCypher) Decrypt(str string) string {
	strBuilder := strings.Builder{}

	for _, char := range str {
		if rep, ok := cypher.reverseKey[char]; ok {
			strBuilder.WriteRune(rep)
		} else {
			strBuilder.WriteRune(char)
		}

	}
	return strBuilder.String()
}
