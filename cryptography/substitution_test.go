package cryptography_test

import (
	"testing"

	"github.com/shreyghildiyal/cryptoAlgo/cryptography"
)

// type testStruct struct {
// 	key        string
// 	plaintext  string
// 	cyphertext string
// }

// var testData = []testStruct{
// 	{
// 		key: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
// 		plaintext: "abcd",
// 		cyphertext: "abcd",

// 	},
// 	{
// 		key: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
// 		plaintext: "abcd",
// 		cyphertext: "abcd",
// 	},
// }

func TestSubstitutionCypher(t *testing.T) {

	key := "bacdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	plaintext := "abcd"
	expectedCyphertext := "bacd"

	cypher, err := cryptography.NewEnglishSubstitutionCypher(key)
	if err != nil {
		t.Fatal("error creating a substitution cypher", err)
	}

	cypherText := cypher.Encrypt(plaintext)
	if cypherText != expectedCyphertext {
		t.Fatal("the cyphertext is not as expected")
	}

	newPlainText := cypher.Decrypt(cypherText)
	if plaintext != newPlainText {
		t.Fatal("the decryption failed")
	}
}

func TestSubstitutionCypher2(t *testing.T) {

	key := "cabdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	plaintext := "abcd"
	expectedCyphertext := "cabd"

	cypher, err := cryptography.NewEnglishSubstitutionCypher(key)
	if err != nil {
		t.Fatal("error creating a substitution cypher", err)
	}

	cypherText := cypher.Encrypt(plaintext)
	if cypherText != expectedCyphertext {
		t.Fatal("the cyphertext is not as expected")
	}

	newPlainText := cypher.Decrypt(cypherText)
	if plaintext != newPlainText {
		t.Fatal("the decryption failed")
	}
}

// Substitution cypher is not commutative
func TestSubstitutionCypherCommutative(t *testing.T) {

	key1 := map[rune]rune{
		'a': 'b',
		'b': 'c',
		'c': 'd',
		'd': 'a',
	}
	cypher1, _ := cryptography.NewSubstitutionCypherFromMap(key1)
	key2 := map[rune]rune{
		'a': 'b',
		'b': 'a',
		'c': 'd',
		'd': 'c',
	}
	cypher2, _ := cryptography.NewSubstitutionCypherFromMap(key2)

	plainText := "aabbccdd"

	cypherText1 := cypher1.Encrypt(plainText)

	cypherText2 := cypher2.Encrypt(cypherText1)

	decrypted1 := cypher1.Decrypt(cypherText2)

	decrypted2 := cypher2.Decrypt(decrypted1)

	if decrypted2 == plainText {
		t.Fail()
	}
}
